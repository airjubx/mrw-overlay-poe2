# Path of Building files

`pob.zip` in this folder is built into the app: the files of
[Path of Building Community (PoE2)](https://github.com/PathOfBuildingCommunity/PathOfBuilding-PoE2)
(MIT) that the build comparison runs without a window, LuaJIT runtime included.
It is not kept in the repository; make it from a checkout of the version named
in `build/pob/main.go` (the release workflow does the same):

```
git clone --depth 1 --branch "$(go run ./build/pob -tag)" https://github.com/PathOfBuildingCommunity/PathOfBuilding-PoE2 pob-src
go run ./build/pob -from pob-src
```

Without it the app builds and runs as before; only the build comparison (Alt+B)
says it is not part of that build.
