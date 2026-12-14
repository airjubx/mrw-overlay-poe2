// Whether the player has a build loaded for the comparison (Alt+B), shared by
// every window that shows an "Effect on the build" button. Without a build the
// buttons stay hidden; rev changes with every change to the build.
import { Events } from '@wailsio/runtime'
import { AppService } from '../../bindings/poe2filter/internal/app'
import type { Status } from '../../bindings/poe2filter/internal/pob/models'

export const build = $state({ status: null as Status | null })

let started = false

/** Starts following the build comparison's status (once per window). */
export function followBuildStatus() {
  if (started) return
  started = true
  AppService.BuildStatus().then((s) => (build.status = s)).catch(() => {})
  Events.On('build-status', (event) => (build.status = event.data as Status))
}
