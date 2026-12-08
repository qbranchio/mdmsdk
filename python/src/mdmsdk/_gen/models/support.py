from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar, BinaryIO, TextIO, TYPE_CHECKING, Generator

from attrs import define as _attrs_define
from attrs import field as _attrs_field

from ..types import UNSET, Unset

from ..models.support_levels_item import SupportLevelsItem
from ..types import UNSET, Unset
from typing import cast






T = TypeVar("T", bound="Support")



@_attrs_define
class Support:
    """ 
        Attributes:
            deprecated_os (str | Unset):
            levels (list[SupportLevelsItem] | Unset): The enrollment levels that can take it. Always set on an entry; on a
                key, empty means the entry's.
            min_os (str | Unset):
     """

    deprecated_os: str | Unset = UNSET
    levels: list[SupportLevelsItem] | Unset = UNSET
    min_os: str | Unset = UNSET
    additional_properties: dict[str, Any] = _attrs_field(init=False, factory=dict)





    def to_dict(self) -> dict[str, Any]:
        deprecated_os = self.deprecated_os

        levels: list[str] | Unset = UNSET
        if not isinstance(self.levels, Unset):
            levels = []
            for levels_item_data in self.levels:
                levels_item = levels_item_data.value
                levels.append(levels_item)



        min_os = self.min_os


        field_dict: dict[str, Any] = {}
        field_dict.update(self.additional_properties)
        field_dict.update({
        })
        if deprecated_os is not UNSET:
            field_dict["deprecated_os"] = deprecated_os
        if levels is not UNSET:
            field_dict["levels"] = levels
        if min_os is not UNSET:
            field_dict["min_os"] = min_os

        return field_dict



    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        deprecated_os = d.pop("deprecated_os", UNSET)

        _levels = d.pop("levels", UNSET)
        levels: list[SupportLevelsItem] | Unset = UNSET
        if _levels is not UNSET:
            levels = []
            for levels_item_data in _levels:
                levels_item = SupportLevelsItem(levels_item_data)



                levels.append(levels_item)


        min_os = d.pop("min_os", UNSET)

        support = cls(
            deprecated_os=deprecated_os,
            levels=levels,
            min_os=min_os,
        )


        support.additional_properties = d
        return support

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
