from enum import StrEnum

class CatalogEntryGroup(StrEnum):
    ACCOUNTS = "accounts"
    APPS = "apps"
    CAMERA = "camera"
    CONTENT = "content"
    DEVICE = "device"
    HOME = "home"
    MESSAGES = "messages"
    NETWORK = "network"
    PASSCODE = "passcode"
    SECURITY = "security"
    SYSTEM = "system"

    def __str__(self) -> str:
        return str(self.value)
