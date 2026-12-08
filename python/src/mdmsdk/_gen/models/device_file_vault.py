from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar, BinaryIO, TextIO, TYPE_CHECKING, Generator

from attrs import define as _attrs_define
from attrs import field as _attrs_field

from ..types import UNSET, Unset

from typing import cast
import datetime






T = TypeVar("T", bound="DeviceFileVault")



@_attrs_define
class DeviceFileVault:
    """ What a Mac whose policy holds FileVault last reported, through the SecurityInfo the controller asks for. Null before
    it reported, and for iPhones and iPads.

        Attributes:
            enabled (bool):
            recovery_key_escrowed (bool): Whether the Mac escrowed its personal recovery key; read it with GET .../recovery-
                key.
            reported_at (datetime.datetime):
     """

    enabled: bool
    recovery_key_escrowed: bool
    reported_at: datetime.datetime
    additional_properties: dict[str, Any] = _attrs_field(init=False, factory=dict)





    def to_dict(self) -> dict[str, Any]:
        enabled = self.enabled

        recovery_key_escrowed = self.recovery_key_escrowed

        reported_at = self.reported_at.isoformat()


        field_dict: dict[str, Any] = {}
        field_dict.update(self.additional_properties)
        field_dict.update({
            "enabled": enabled,
            "recovery_key_escrowed": recovery_key_escrowed,
            "reported_at": reported_at,
        })

        return field_dict



    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        enabled = d.pop("enabled")

        recovery_key_escrowed = d.pop("recovery_key_escrowed")

        reported_at = datetime.datetime.fromisoformat(d.pop("reported_at"))




        device_file_vault = cls(
            enabled=enabled,
            recovery_key_escrowed=recovery_key_escrowed,
            reported_at=reported_at,
        )


        device_file_vault.additional_properties = d
        return device_file_vault

    @property
    def additional_keys(self) -> list[str]:
        return list(self.additional_properties.keys())

    def __getitem__(self, key: str) -> Any:
        return self.additional_properties[key]

    def __setitem__(self, key: str, value: Any) -> None:
        self.additional_properties[key] = value

    def __delitem__(self, key: str) -> None:
        del self.additional_properties[key]

    def __contains__(self, key: str) -> bool:
        return key in self.additional_properties
