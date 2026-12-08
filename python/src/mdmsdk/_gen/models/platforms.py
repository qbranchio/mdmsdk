from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar, BinaryIO, TextIO, TYPE_CHECKING, Generator

from attrs import define as _attrs_define
from attrs import field as _attrs_field

from ..types import UNSET, Unset

from ..types import UNSET, Unset
from typing import cast

if TYPE_CHECKING:
  from ..models.support import Support





T = TypeVar("T", bound="Platforms")



@_attrs_define
class Platforms:
    """ 
        Attributes:
            ios (Support | Unset):
            macos (Support | Unset):
     """

    ios: Support | Unset = UNSET
    macos: Support | Unset = UNSET
    additional_properties: dict[str, Any] = _attrs_field(init=False, factory=dict)





    def to_dict(self) -> dict[str, Any]:
        from ..models.support import Support # noqa: PLC0415
        ios: dict[str, Any] | Unset = UNSET
        if not isinstance(self.ios, Unset):
            ios = self.ios.to_dict()

        macos: dict[str, Any] | Unset = UNSET
        if not isinstance(self.macos, Unset):
            macos = self.macos.to_dict()


        field_dict: dict[str, Any] = {}
        field_dict.update(self.additional_properties)
        field_dict.update({
        })
        if ios is not UNSET:
            field_dict["ios"] = ios
        if macos is not UNSET:
            field_dict["macos"] = macos

        return field_dict



    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.support import Support # noqa: PLC0415
        d = dict(src_dict)
        _ios = d.pop("ios", UNSET)
        ios: Support | Unset
        if isinstance(_ios,  Unset):
            ios = UNSET
        else:
            ios = Support.from_dict(_ios)




        _macos = d.pop("macos", UNSET)
        macos: Support | Unset
        if isinstance(_macos,  Unset):
            macos = UNSET
        else:
            macos = Support.from_dict(_macos)




        platforms = cls(
            ios=ios,
            macos=macos,
        )


        platforms.additional_properties = d
        return platforms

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
