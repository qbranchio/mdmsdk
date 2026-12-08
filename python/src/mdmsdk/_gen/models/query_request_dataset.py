from enum import StrEnum

class QueryRequestDataset(StrEnum):
    ACTIVITY = "activity"
    COMMANDS = "commands"
    DEVICES = "devices"
    SETTINGS = "settings"

    def __str__(self) -> str:
        return str(self.value)
