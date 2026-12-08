from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar, BinaryIO, TextIO, TYPE_CHECKING, Generator

from attrs import define as _attrs_define
from attrs import field as _attrs_field

from ..types import UNSET, Unset

from ..models.me_organization_kind import MeOrganizationKind






T = TypeVar("T", bound="MeOrganization")



@_attrs_define
class MeOrganization:
    """ 
        Attributes:
            current (bool):
            kind (MeOrganizationKind): tenant (the admin app), account (an account's console), or platform.
            name (str): The tenant's or account's name, or Platform.
            org_id (str): The Auth0 organization id: the organization parameter of a sign-in.
     """

    current: bool
    kind: MeOrganizationKind
    name: str
    org_id: str
    additional_properties: dict[str, Any] = _attrs_field(init=False, factory=dict)





    def to_dict(self) -> dict[str, Any]:
        current = self.current

        kind = self.kind.value

        name = self.name

        org_id = self.org_id


        field_dict: dict[str, Any] = {}
        field_dict.update(self.additional_properties)
        field_dict.update({
            "current": current,
            "kind": kind,
            "name": name,
            "org_id": org_id,
        })

        return field_dict



    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        current = d.pop("current")

        kind = MeOrganizationKind(d.pop("kind"))




        name = d.pop("name")

        org_id = d.pop("org_id")

        me_organization = cls(
            current=current,
            kind=kind,
            name=name,
            org_id=org_id,
        )


        me_organization.additional_properties = d
        return me_organization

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
