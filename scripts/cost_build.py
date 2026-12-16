"""Compile one shared runner and link each API implementation separately."""

from native_parity import run


FLAGS = ["-std=c++20", "-Wall", "-Wextra", "-Werror", "-fno-lto", "-fno-pie", "-gdwarf-4"]


def build(cxx, units, work, mode, flags):
    objects = {}
    for name, source in units.items():
        obj = work / f"{name}-{mode}.o"
        run([cxx, *FLAGS, *flags, "-I", work, "-c", source, "-o", obj], work)
        objects[name] = obj
    runner = objects.pop("runner")
    binaries = {}
    for name, obj in objects.items():
        binary = obj.with_suffix(".exe")
        run([cxx, "-no-pie", *flags, runner, obj, "-o", binary], work)
        binaries[name] = binary
    return objects, binaries
