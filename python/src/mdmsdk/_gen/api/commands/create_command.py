from http import HTTPStatus
from typing import Any, cast
from urllib.parse import quote

import httpx2

from ...client import AuthenticatedClient, Client
from ...types import Response, UNSET
from ... import errors

from ...models.command_accepted import CommandAccepted
from ...models.command_request import CommandRequest
from ...models.problem import Problem
from ...types import UNSET, Unset
from typing import cast
from uuid import UUID



def _get_kwargs(
    tenant: str,
    id: UUID,
    *,
    body: CommandRequest,
    idempotency_key: str | Unset = UNSET,
    mdm_actor: str | Unset = UNSET,

) -> dict[str, Any]:
    headers: dict[str, Any] = {}
    if not isinstance(idempotency_key, Unset):
        headers["Idempotency-Key"] = idempotency_key

    if not isinstance(mdm_actor, Unset):
        headers["Mdm-Actor"] = mdm_actor



    

    

    _kwargs: dict[str, Any] = {
        "method": "post",
        "url": "/api/v1/tenants/{tenant}/devices/{id}/commands".format(tenant=quote(str(tenant), safe=""),id=quote(str(id), safe=""),),
    }

    _kwargs["json"] = body.to_dict()

    headers["Content-Type"] = "application/json"

    _kwargs["headers"] = headers
    return _kwargs



def _parse_response(*, client: AuthenticatedClient | Client, response: httpx2.Response) -> CommandAccepted | Problem | None:
    if response.status_code == 202:
        response_202 = CommandAccepted.from_dict(response.json())



        return response_202

    if response.status_code == 400:
        response_400 = Problem.from_dict(response.json())



        return response_400

    if response.status_code == 401:
        response_401 = Problem.from_dict(response.json())



        return response_401

    if response.status_code == 403:
        response_403 = Problem.from_dict(response.json())



        return response_403

    if response.status_code == 404:
        response_404 = Problem.from_dict(response.json())



        return response_404

    if response.status_code == 409:
        response_409 = Problem.from_dict(response.json())



        return response_409

    if response.status_code == 422:
        response_422 = Problem.from_dict(response.json())



        return response_422

    if response.status_code == 429:
        response_429 = Problem.from_dict(response.json())



        return response_429

    if client.raise_on_unexpected_status:
        raise errors.UnexpectedStatus(response.status_code, response.content)
    else:
        return None


def _build_response(*, client: AuthenticatedClient | Client, response: httpx2.Response) -> Response[CommandAccepted | Problem]:
    return Response(
        status_code=HTTPStatus(response.status_code),
        content=response.content,
        headers=response.headers,
        parsed=_parse_response(client=client, response=response),
    )


def sync_detailed(
    tenant: str,
    id: UUID,
    *,
    client: AuthenticatedClient,
    body: CommandRequest,
    idempotency_key: str | Unset = UNSET,
    mdm_actor: str | Unset = UNSET,

) -> Response[CommandAccepted | Problem]:
    """ Send a command

     Accepts a command for an enrolled device. It is handed to the MDM server after the request commits;
    its status says where it is (GET .../commands/{command}). Returns 409 for any other device. Unenroll
    asks the device to remove its enrollment profile (RemoveProfile), which ends its management and
    removes every setting and declaration it installed; the device record stays, and device.unenrolled
    follows its CheckOut.

    Args:
        tenant (str):
        id (UUID):
        idempotency_key (str | Unset):
        mdm_actor (str | Unset):
        body (CommandRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[CommandAccepted | Problem]
     """


    kwargs = _get_kwargs(
        tenant=tenant,
id=id,
body=body,
idempotency_key=idempotency_key,
mdm_actor=mdm_actor,

    )

    response = client.get_httpx_client().request(
        **kwargs,
    )

    return _build_response(client=client, response=response)

def sync(
    tenant: str,
    id: UUID,
    *,
    client: AuthenticatedClient,
    body: CommandRequest,
    idempotency_key: str | Unset = UNSET,
    mdm_actor: str | Unset = UNSET,

) -> CommandAccepted | Problem | None:
    """ Send a command

     Accepts a command for an enrolled device. It is handed to the MDM server after the request commits;
    its status says where it is (GET .../commands/{command}). Returns 409 for any other device. Unenroll
    asks the device to remove its enrollment profile (RemoveProfile), which ends its management and
    removes every setting and declaration it installed; the device record stays, and device.unenrolled
    follows its CheckOut.

    Args:
        tenant (str):
        id (UUID):
        idempotency_key (str | Unset):
        mdm_actor (str | Unset):
        body (CommandRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        CommandAccepted | Problem
     """


    return sync_detailed(
        tenant=tenant,
id=id,
client=client,
body=body,
idempotency_key=idempotency_key,
mdm_actor=mdm_actor,

    ).parsed

async def asyncio_detailed(
    tenant: str,
    id: UUID,
    *,
    client: AuthenticatedClient,
    body: CommandRequest,
    idempotency_key: str | Unset = UNSET,
    mdm_actor: str | Unset = UNSET,

) -> Response[CommandAccepted | Problem]:
    """ Send a command

     Accepts a command for an enrolled device. It is handed to the MDM server after the request commits;
    its status says where it is (GET .../commands/{command}). Returns 409 for any other device. Unenroll
    asks the device to remove its enrollment profile (RemoveProfile), which ends its management and
    removes every setting and declaration it installed; the device record stays, and device.unenrolled
    follows its CheckOut.

    Args:
        tenant (str):
        id (UUID):
        idempotency_key (str | Unset):
        mdm_actor (str | Unset):
        body (CommandRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[CommandAccepted | Problem]
     """


    kwargs = _get_kwargs(
        tenant=tenant,
id=id,
body=body,
idempotency_key=idempotency_key,
mdm_actor=mdm_actor,

    )

    response = await client.get_async_httpx_client().request(
        **kwargs
    )

    return _build_response(client=client, response=response)

async def asyncio(
    tenant: str,
    id: UUID,
    *,
    client: AuthenticatedClient,
    body: CommandRequest,
    idempotency_key: str | Unset = UNSET,
    mdm_actor: str | Unset = UNSET,

) -> CommandAccepted | Problem | None:
    """ Send a command

     Accepts a command for an enrolled device. It is handed to the MDM server after the request commits;
    its status says where it is (GET .../commands/{command}). Returns 409 for any other device. Unenroll
    asks the device to remove its enrollment profile (RemoveProfile), which ends its management and
    removes every setting and declaration it installed; the device record stays, and device.unenrolled
    follows its CheckOut.

    Args:
        tenant (str):
        id (UUID):
        idempotency_key (str | Unset):
        mdm_actor (str | Unset):
        body (CommandRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        CommandAccepted | Problem
     """


    return (await asyncio_detailed(
        tenant=tenant,
id=id,
client=client,
body=body,
idempotency_key=idempotency_key,
mdm_actor=mdm_actor,

    )).parsed
