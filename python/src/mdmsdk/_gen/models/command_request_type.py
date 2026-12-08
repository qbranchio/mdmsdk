from enum import StrEnum

class CommandRequestType(StrEnum):
    DEVICEINFORMATION = "DeviceInformation"
    DEVICELOCK = "DeviceLock"
    UNENROLL = "Unenroll"

    def __str__(self) -> str:
        return str(self.value)
