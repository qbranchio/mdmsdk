from enum import StrEnum

class QueryRequestGroupByItem(StrEnum):
    ACTOR = "actor"
    CATEGORY = "category"
    COMMAND = "command"
    COMMAND_STATUS = "command_status"
    MODEL = "model"
    OS_BEHIND = "os_behind"
    OS_VERSION = "os_version"
    PLATFORM = "platform"
    POLICY = "policy"
    SETTING = "setting"
    SETTING_STATE = "setting_state"
    STATE = "state"
    SUPERVISED = "supervised"
    TENANT = "tenant"
    TIME = "time"

    def __str__(self) -> str:
        return str(self.value)
