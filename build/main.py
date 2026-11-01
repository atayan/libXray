# main.py
import os
import sys

from app.android import AndroidBuilder
from app.apple_go import AppleGoBuilder
from app.apple_gomobile import AppleGoMobileBuilder
from app.linux import LinuxBuilder
from app.windows import WindowsBuilder
from app.android_so import AndroidSoBuilder

LOCAL_ARG = "local"


def build_dir_path():
    file_dir = os.path.dirname(__file__)
    dir_path = os.path.abspath(file_dir)
    return dir_path


def parse_local_arg(args: list[str]) -> bool:
    if not args:
        return False
    if args == [LOCAL_ARG]:
        return True
    raise Exception(f"unsupported args: {args}")


if __name__ == "__main__":
    print(sys.argv)
    platform = sys.argv[1]

    if platform == "apple":
        tool = sys.argv[2]
        use_local_xray_core = parse_local_arg(sys.argv[3:])
        if tool == "go":
            builder = AppleGoBuilder(build_dir_path(), use_local_xray_core)
            builder.build()
        elif tool == "gomobile":
            builder = AppleGoMobileBuilder(build_dir_path(), use_local_xray_core)
            builder.build()
        else:
            raise Exception(f"platform {platform} tool {tool} not supported")

    elif platform == "android":
        use_local_xray_core = parse_local_arg(sys.argv[2:])
        builder = AndroidBuilder(build_dir_path(), use_local_xray_core)
        builder.build()

    elif platform == "linux":
        use_local_xray_core = parse_local_arg(sys.argv[2:])
        builder = LinuxBuilder(build_dir_path(), use_local_xray_core)
        builder.build()

    elif platform == "windows":
        use_local_xray_core = parse_local_arg(sys.argv[2:])
        builder = WindowsBuilder(build_dir_path(), use_local_xray_core)
        builder.build()

    elif platform == "android-so":
        # android-so [c-shared|c-archive] [local] — both optional, any order.
        args = sys.argv[2:]
        use_local_xray_core = LOCAL_ARG in args
        modes = [a for a in args if a != LOCAL_ARG]
        if len(modes) > 1 or (modes and modes[0] not in ("c-shared", "c-archive")):
            raise Exception(f"unsupported args: {args}")
        build_mode = modes[0] if modes else "c-shared"
        builder = AndroidSoBuilder(
            build_dir_path(),
            use_local_xray_core=use_local_xray_core,
            build_mode=build_mode,
        )
        builder.build()

    else:
        raise Exception(f"platform {platform} not supported")
