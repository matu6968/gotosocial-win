@echo off

:: Grab environment variables and set defaults + requirements.
set GO_BUILDTAGS=
set GO_BUILDTAGS=%EXT_GO_BUILDTAGS% netgo osusergo static_build timetzdata nomsgpack stdlibjson
if defined VERSION (
    set "VERSION=%VERSION%"
) else (
    for /f "delims=" %%A in ('git describe --tags --abbrev=0 2^>nul') do set "VERSION=%%A"
)
for /f "delims=" %%A in ('go env GOARCH 2^>nul') do set ARCH=%%A
for /f "delims=" %%A in ('go env GOOS 2^>nul') do set OS=%%A
set GO_LDFLAGS=
set GO_LDFLAGS=%GO_LDFLAGS% -s -w -extldflags '-static' -X 'main.version=%VERSION%'
set GO_GCFLAGS=%GO_GCFLAGS%
set CGO_ENABLED=0

:: Maintain old $DEBUG compat.
if defined DEBUG (
    set "GO_BUILDTAGS=%GO_BUILDTAGS% debugenv"
)

:: Available Go build tags, with explanation, followed by benefits of enabling it:
:: - timetzdata:     embed timezone database inside binary                          (allow setting local time inside Docker containers, at cost of 450KB)
:: - nomsgpack:      removes msgpack encoding from gin (which we don't use anyway)  (reduced binary size)
:: - stdlibjson:     sets encoding/json instead of goccy/go-json for minio          (reduced binary size)
:: - nootel:         disables compiling-in otel support                             (reduced binary size)
:: - nosqlite:       disables compiling-in sqlite support                           (reduced binary size)
:: - nopostgres:     disables compiling-in postgres support                         (reduced binary size)
:: - nos3:           disables compiling-in S3 storage support                       (reduced binary size)
:: - nooidc:         disables compiling-in OIDC support                             (reduced binary size)
:: - noerrcaller:    disables caller function prefix in errors                      (slightly better performance, at cost of err readability)
:: - debug:          enables /debug/pprof endpoint                                  (adds debug, at mild performance cost)
:: - debugenv:       enables /debug/pprof endpoint if DEBUG=1 env during runtime    (adds debug, at mild performance cost)
:: - moderncsqlite3: reverts to using the C-to-Go transpiled SQLite driver          (disables the WASM-based SQLite driver)
::
:: - nowasmffmpeg: [UNSUPPORTED] removes WebAssembly ffmpeg, ffprobe, relying instead on host-installed ffmpeg, ffprobe binaries.
:: - nowasm:       [UNSUPPORTED] removes all WebAssembly from build. It is the same as passing "nowasmffmpeg, moderncsqlite3".
:: Set the available build tags using EXT_GO_BUILDTAGS.
:: allow cross compilation
set GOOS=
set GOARCH=
@echo on
go run scripts/resource_windows.go -version %VERSION% -syso cmd/gotosocial/resource_windows_%ARCH%.syso -arch %ARCH%
@echo off
set GOOS=%OS%
set GOARCH=%ARCH%
@echo on
go build -trimpath -v -tags "%GO_BUILDTAGS%" -ldflags="%GO_LDFLAGS%" -gcflags="%GO_GCFLAGS%" ./cmd/gotosocial
del cmd\gotosocial\resource_windows_%ARCH%.syso
