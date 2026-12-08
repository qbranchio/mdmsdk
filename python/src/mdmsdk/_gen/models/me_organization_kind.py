from enum import StrEnum

class MeOrganizationKind(StrEnum):
    ACCOUNT = "account"
    PLATFORM = "platform"
    TENANT = "tenant"

    def __str__(self) -> str:
        return str(self.value)
