from enum import StrEnum

class QueryFiltersCommandStatusItem(StrEnum):
    CANCELLED = "cancelled"
    DONE = "done"
    FAILED = "failed"
    NOT_NOW = "not_now"
    PENDING = "pending"

    def __str__(self) -> str:
        return str(self.value)
