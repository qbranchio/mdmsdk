from enum import StrEnum

class DevicePlatformType1(StrEnum):
    IOS = "ios"
    MACOS = "macos"
    UNSUPPORTED = "unsupported"

    def __str__(self) -> str:
        return str(self.value)
