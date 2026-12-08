from http import HTTPStatus
from typing import Any, cast
from urllib.parse import quote

import httpx2

from ...client import AuthenticatedClient, Client
from ...types import Response, UNSET
from ... import errors

from ...models.problem import Problem
from ...models.template import Template
from ...types import UNSET, Unset
from typing import cast



def _get_kwargs(
    *,
    mdm_actor: str | Unset = UNSET,

) -> dict[str, Any]:
    headers: dict[str, Any] = {}
    if not isinstance(mdm_actor, Unset):
        headers["Mdm-Actor"] = mdm_actor



    

    

    _kwargs: dict[str, Any] = {
        "method": "get",
        "url": "/api/v1/templates",
    }


    _kwargs["headers"] = headers
    return _kwargs



def _parse_response(*, client: AuthenticatedClient | Client, response: httpx2.Response) -> Problem | list[Template] | None:
    if response.status_code == 200:
        response_200 = []
        _response_200 = response.json()
        for response_200_item_data in (_response_200):
            response_200_item = Template.from_dict(response_200_item_data)



            response_200.append(response_200_item)

        return response_200

    if response.status_code == 401:
        response_401 = Problem.from_dict(response.json())



        return response_401

    if response.status_code == 403:
        response_403 = Problem.from_dict(response.json())



        return response_403

    if response.status_code == 429:
        response_429 = Problem.from_dict(response.json())



        return response_429

    if client.raise_on_unexpected_status:
        raise errors.UnexpectedStatus(response.status_code, response.content)
    else:
        return None


def _build_response(*, client: AuthenticatedClient | Client, response: httpx2.Response) -> Response[Problem | list[Template]]:
    return Response(
        status_code=HTTPStatus(response.status_code),
        content=response.content,
        headers=response.headers,
        parsed=_parse_response(client=client, response=response),
    )


def sync_detailed(
    *,
    client: AuthenticatedClient,
    mdm_actor: str | Unset = UNSET,

) -> Response[Problem | list[Template]]:
    """ Built-in profile templates

     Item lists most tenants want, to copy into a profile (createProfile with a template's items) and
    change. A copy never follows later edits to the template. Items a device's platform or level cannot
    take are left out of its policy and reported, as for any profile.

    Args:
        mdm_actor (str | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[Problem | list[Template]]
     """


    kwargs = _get_kwargs(
        mdm_actor=mdm_actor,

    )

    response = client.get_httpx_client().request(
        **kwargs,
    )

    return _build_response(client=client, response=response)

def sync(
    *,
    client: AuthenticatedClient,
    mdm_actor: str | Unset = UNSET,

) -> Problem | list[Template] | None:
    """ Built-in profile templates

     Item lists most tenants want, to copy into a profile (createProfile with a template's items) and
    change. A copy never follows later edits to the template. Items a device's platform or level cannot
    take are left out of its policy and reported, as for any profile.

    Args:
        mdm_actor (str | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Problem | list[Template]
     """


    return sync_detailed(
        client=client,
mdm_actor=mdm_actor,

    ).parsed

async def asyncio_detailed(
    *,
    client: AuthenticatedClient,
    mdm_actor: str | Unset = UNSET,

) -> Response[Problem | list[Template]]:
    """ Built-in profile templates

     Item lists most tenants want, to copy into a profile (createProfile with a template's items) and
    change. A copy never follows later edits to the template. Items a device's platform or level cannot
    take are left out of its policy and reported, as for any profile.

    Args:
        mdm_actor (str | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[Problem | list[Template]]
     """


    kwargs = _get_kwargs(
        mdm_actor=mdm_actor,

    )

    response = await client.get_async_httpx_client().request(
        **kwargs
    )

    return _build_response(client=client, response=response)

async def asyncio(
    *,
    client: AuthenticatedClient,
    mdm_actor: str | Unset = UNSET,

) -> Problem | list[Template] | None:
    """ Built-in profile templates

     Item lists most tenants want, to copy into a profile (createProfile with a template's items) and
    change. A copy never follows later edits to the template. Items a device's platform or level cannot
    take are left out of its policy and reported, as for any profile.

    Args:
        mdm_actor (str | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Problem | list[Template]
     """


    return (await asyncio_detailed(
        client=client,
mdm_actor=mdm_actor,

    )).parsed
