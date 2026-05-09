# Walker test fixtures

`TestWalker_PopulatesFromFixtures` reads every file under `testdata/elf/` and parses it as ELF, then asserts the walker correctly groups dependencies by architecture. The test `t.Skip`s if the directory is empty, so this is only required when you want to actually exercise the parser end-to-end.

## Generate fixtures

You need real, dynamically-linked ELF binaries — pure-Go cross-compiled binaries are statically linked and won't have `DT_NEEDED` entries.

The easiest path on macOS is to copy small dynamically-linked binaries out of an Alpine container. `busybox` on Alpine links against `libc.musl-*.so.1` and is tiny.

```sh
docker run --rm -v "$PWD/elf:/out" alpine \
    sh -c 'cp /bin/busybox /out/busybox-x86_64'

docker run --rm --platform linux/arm64 -v "$PWD/elf:/out" alpine \
    sh -c 'cp /bin/busybox /out/busybox-aarch64'
```

On a Linux box with multi-arch packages installed, `cp /usr/bin/true elf/x86_64-true` works just as well.

## Don't commit large fixtures

A single busybox is ~700KB. Keep the fixture set small (a couple of binaries per arch is plenty); large binaries inflate the repo unnecessarily.
