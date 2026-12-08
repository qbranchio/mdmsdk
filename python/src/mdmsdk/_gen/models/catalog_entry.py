from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar, BinaryIO, TextIO, TYPE_CHECKING, Generator

from attrs import define as _attrs_define
from attrs import field as _attrs_field

from ..types import UNSET, Unset

from ..models.catalog_entry_group import CatalogEntryGroup
from ..models.catalog_entry_kind import CatalogEntryKind
from ..types import UNSET, Unset
from typing import cast

if TYPE_CHECKING:
  from ..models.catalog_key import CatalogKey
  from ..models.platforms import Platforms





T = TypeVar("T", bound="CatalogEntry")



@_attrs_define
class CatalogEntry:
    """ 
        Attributes:
            description (str):
            group (CatalogEntryGroup):
            id (str):
            keys (list[CatalogKey]):
            kind (CatalogEntryKind):
            platforms (Platforms):
            title (str):
            type_ (str):
            multiple (bool | Unset):
     """

    description: str
    group: CatalogEntryGroup
    id: str
    keys: list[CatalogKey]
    kind: CatalogEntryKind
    platforms: Platforms
    title: str
    type_: str
    multiple: bool | Unset = UNSET
    additional_properties: dict[str, Any] = _attrs_field(init=False, factory=dict)





    def to_dict(self) -> dict[str, Any]:
        from ..models.catalog_key import CatalogKey # noqa: PLC0415
        from ..models.platforms import Platforms # noqa: PLC0415
        description = self.description

        group = self.group.value

        id = self.id

        keys = []
        for keys_item_data in self.keys:
            keys_item = keys_item_data.to_dict()
            keys.append(keys_item)



        kind = self.kind.value

        platforms = self.platforms.to_dict()

        title = self.title

        type_ = self.type_

        multiple = self.multiple


        field_dict: dict[str, Any] = {}
        field_dict.update(self.additional_properties)
        field_dict.update({
            "description": description,
            "group": group,
            "id": id,
            "keys": keys,
            "kind": kind,
            "platforms": platforms,
            "title": title,
            "type": type_,
        })
        if multiple is not UNSET:
            field_dict["multiple"] = multiple

        return field_dict



    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.catalog_key import CatalogKey # noqa: PLC0415
        from ..models.platforms import Platforms # noqa: PLC0415
        d = dict(src_dict)
        description = d.pop("description")

        group = CatalogEntryGroup(d.pop("group"))




        id = d.pop("id")

        keys = []
        _keys = d.pop("keys")
        for keys_item_data in (_keys):
            keys_item = CatalogKey.from_dict(keys_item_data)



            keys.append(keys_item)


        kind = CatalogEntryKind(d.pop("kind"))




        platforms = Platforms.from_dict(d.pop("platforms"))




        title = d.pop("title")

        type_ = d.pop("type")

        multiple = d.pop("multiple", UNSET)

        catalog_entry = cls(
            description=description,
            group=group,
            id=id,
            keys=keys,
            kind=kind,
            platforms=platforms,
            title=title,
            type_=type_,
            multiple=multiple,
        )


        catalog_entry.additional_properties = d
        return catalog_entry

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
