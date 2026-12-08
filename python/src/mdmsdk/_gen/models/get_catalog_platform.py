from enum import StrEnum

class GetCatalogPlatform(StrEnum):
    IOS = "ios"
    MACOS = "macos"

    def __str__(self) -> str:
        return str(self.value)
