//go:build windows

package storeupdate

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"syscall"
	"time"
	"unsafe"

	ole "github.com/go-ole/go-ole"
)

// Interface IDs and vtable slots come from windows.services.store.h and
// ShObjIdl_core.h of the Windows SDK 10.0.26100.
var (
	iidStoreContextStatics  = ole.NewGUID("{9c06ee5f-15c0-4e72-9330-d6191cebd19c}")
	iidStoreContext3        = ole.NewGUID("{e26226ca-1a01-4730-85a6-ecc896e4ae38}")
	iidInitializeWithWindow = ole.NewGUID("{3e68d4bd-7135-4d10-8018-9fb6d9f33fa1}")
	iidAsyncInfo            = ole.NewGUID("{00000036-0000-0000-c000-000000000046}")
	// IIterable<StorePackageUpdate>
	iidUpdates = ole.NewGUID("{6b076c51-849e-5ec5-aed5-9b0585591902}")

	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procRegisterAppRestart    = kernel32.NewProc("RegisterApplicationRestart")
	procUnregisterAppRestart  = kernel32.NewProc("UnregisterApplicationRestart")
	errCheckTimeout           = errors.New("the Microsoft Store did not answer")
	checkTimeout              = time.Minute
	restartOnlyForNewVersions = uintptr(1 | 2 | 8) // not after a crash, a hang or a reboot
)

const (
	slotQueryInterface   = 0
	slotRelease          = 2
	slotGetDefault       = 6
	slotGetUpdates       = 23
	slotDownloadInstall  = 25
	slotCanBeSilent      = 6 // IStoreContext3
	slotSilentInstall    = 8
	slotInitWithWindow   = 3
	slotAsyncStatus      = 7
	slotAsyncError       = 8
	slotAsyncCancel      = 9
	slotGetResults       = 8  // IAsyncOperation
	slotProgressResults  = 10 // IAsyncOperationWithProgress
	slotVectorSize       = 7
	slotOverallState     = 6
	stateCompleted       = 3
	stateCanceled        = 4
	stateErrorLowBattery = 6
	stateErrorWiFi       = 7
	stateErrorWiFiNeeded = 8
)

// object is a COM interface pointer: its first field is the vtable.
type object struct{ vtbl *[64]uintptr }

func (o *object) call(slot int, args ...uintptr) error {
	r, _, _ := syscall.SyscallN(o.vtbl[slot], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	if int32(r) < 0 {
		return fmt.Errorf("Microsoft Store: HRESULT 0x%08X", uint32(r))
	}
	return nil
}

func (o *object) release() {
	if o != nil {
		_ = o.call(slotRelease)
	}
}

func (o *object) as(iid *ole.GUID) (*object, error) {
	var out *object
	err := o.call(slotQueryInterface, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	return out, err
}

// Store is the Microsoft Store as Windows offers it to the running package.
// OnUI runs a function on the thread that owns the app's windows and waits
// for it: the Store's question has to be opened from there.
type Store struct{ OnUI func(func()) }

func storeContext() (*object, error) {
	factory, err := ole.RoGetActivationFactory("Windows.Services.Store.StoreContext", iidStoreContextStatics)
	if err != nil {
		return nil, err
	}
	defer factory.Release()
	var ctx *object
	err = (*object)(unsafe.Pointer(factory)).call(slotGetDefault, uintptr(unsafe.Pointer(&ctx)))
	return ctx, err
}

// wait polls an operation from the UI thread until it ends; limit 0 waits
// as long as it takes.
func (s Store) wait(op *object, limit time.Duration) error {
	var info *object
	var err error
	s.OnUI(func() { info, err = op.as(iidAsyncInfo) })
	if err != nil {
		return err
	}
	defer s.OnUI(info.release)
	started := time.Now()
	for {
		var status int32
		s.OnUI(func() { err = info.call(slotAsyncStatus, uintptr(unsafe.Pointer(&status))) })
		switch {
		case err != nil:
			return err
		case status == 1:
			return nil
		case status != 0:
			var code int32
			s.OnUI(func() { _ = info.call(slotAsyncError, uintptr(unsafe.Pointer(&code))) })
			return fmt.Errorf("Microsoft Store: operation status %d, 0x%08X", status, uint32(code))
		case limit > 0 && time.Since(started) > limit:
			s.OnUI(func() { _ = info.call(slotAsyncCancel) })
			return errCheckTimeout
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// updates lists the waiting updates and their number.
func (s Store) updates(ctx *object) (*object, int, error) {
	var op *object
	var err error
	s.OnUI(func() { err = ctx.call(slotGetUpdates, uintptr(unsafe.Pointer(&op))) })
	if err != nil {
		return nil, 0, err
	}
	defer s.OnUI(op.release)
	if err = s.wait(op, checkTimeout); err != nil {
		return nil, 0, err
	}
	var list *object
	var n uint32
	s.OnUI(func() {
		if err = op.call(slotGetResults, uintptr(unsafe.Pointer(&list))); err == nil && list != nil {
			err = list.call(slotVectorSize, uintptr(unsafe.Pointer(&n)))
		}
	})
	return list, int(n), err
}

// startInstall begins the installation without a window of Windows' own: the
// player has just pressed the app's button. Windows allows that only with the
// Store's automatic updates on and no metered connection, and from version
// 1803; otherwise its own question opens.
func startInstall(ctx, updates *object) (op *object, err error) {
	if silent, qiErr := ctx.as(iidStoreContext3); qiErr == nil {
		defer silent.release()
		var allowed byte
		if silent.call(slotCanBeSilent, uintptr(unsafe.Pointer(&allowed))) == nil && allowed != 0 {
			err = silent.call(slotSilentInstall, uintptr(unsafe.Pointer(updates)), uintptr(unsafe.Pointer(&op)))
			return op, err
		}
	}
	err = ctx.call(slotDownloadInstall, uintptr(unsafe.Pointer(updates)), uintptr(unsafe.Pointer(&op)))
	return op, err
}

func (s Store) Available() (bool, error) {
	var ctx *object
	var err error
	s.OnUI(func() { ctx, err = storeContext() })
	if err != nil {
		return false, err
	}
	defer s.OnUI(ctx.release)
	list, n, err := s.updates(ctx)
	if list != nil {
		s.OnUI(list.release)
	}
	return n > 0, err
}

func (s Store) Install(window uintptr) (Outcome, error) {
	var ctx *object
	var err error
	s.OnUI(func() {
		if ctx, err = storeContext(); err != nil {
			return
		}
		var owner *object
		if owner, err = ctx.as(iidInitializeWithWindow); err == nil {
			err = owner.call(slotInitWithWindow, window)
			owner.release()
		}
	})
	if ctx != nil {
		defer s.OnUI(ctx.release)
	}
	if err != nil {
		return Failed, err
	}
	list, n, err := s.updates(ctx)
	if list != nil {
		defer s.OnUI(list.release)
	}
	if err != nil {
		return Failed, err
	}
	if n == 0 {
		return Installed, nil // the Store installed it meanwhile
	}

	// Windows closes the app to replace its files; this has it opened again.
	registerRestart()
	defer procUnregisterAppRestart.Call()
	var op *object
	s.OnUI(func() {
		var updates *object
		if updates, err = list.as(iidUpdates); err != nil {
			return
		}
		defer updates.release()
		op, err = startInstall(ctx, updates)
	})
	if err != nil {
		return Failed, err
	}
	defer s.OnUI(op.release)
	if err = s.wait(op, 0); err != nil {
		return Failed, err
	}
	var state int32
	s.OnUI(func() {
		var result *object
		if err = op.call(slotProgressResults, uintptr(unsafe.Pointer(&result))); err == nil {
			err = result.call(slotOverallState, uintptr(unsafe.Pointer(&state)))
			result.release()
		}
	})
	if err != nil {
		return Failed, err
	}
	log.Printf("store update: ended with state %d", state)
	return outcomeOf(state)
}

func outcomeOf(state int32) (Outcome, error) {
	switch state {
	case stateCompleted:
		return Installed, nil
	case stateCanceled:
		return Canceled, nil
	case stateErrorLowBattery:
		return Failed, errors.New("the battery is too low to install the update")
	case stateErrorWiFi, stateErrorWiFiNeeded:
		return Failed, errors.New("the update needs a Wi-Fi connection")
	}
	return Failed, nil
}

func registerRestart() {
	args := make([]string, 0, len(os.Args))
	for _, a := range os.Args[1:] {
		args = append(args, syscall.EscapeArg(a))
	}
	line, err := syscall.UTF16PtrFromString(strings.Join(args, " "))
	if err != nil {
		return
	}
	if r, _, _ := procRegisterAppRestart.Call(uintptr(unsafe.Pointer(line)), restartOnlyForNewVersions); int32(r) < 0 {
		log.Printf("store update: restart not registered: 0x%08X", uint32(r))
	}
}
