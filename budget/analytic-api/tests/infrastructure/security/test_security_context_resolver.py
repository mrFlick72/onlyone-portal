import asyncio
import threading
from concurrent.futures import ThreadPoolExecutor

from fastapi import FastAPI, Request
from fastapi.testclient import TestClient
from starlette.middleware.base import BaseHTTPMiddleware, RequestResponseEndpoint
from starlette.responses import Response

from app.infrastructure.security.model import SecurityContext, UserName
from app.infrastructure.security.security_container import SecurityConfigContainer


def an_app(both_requests_in: threading.Barrier) -> FastAPI:
    """The real resolver behind a middleware that sets it as SecurityContextInjectorFilter does."""
    resolver = SecurityConfigContainer().security_context_resolver()

    async def authenticate(request: Request, call_next: RequestResponseEndpoint) -> Response:
        user = request.headers["x-user"]
        resolver.set_security_context(SecurityContext(token=user, user_name=UserName(user)))
        return await call_next(request)

    app = FastAPI()
    app.add_middleware(BaseHTTPMiddleware, dispatch=authenticate)

    @app.get("/worker-thread")
    def worker_thread() -> str:
        return resolver.get_security_context().user_name.content

    @app.get("/event-loop")
    async def event_loop() -> str:
        # both users are authenticated before either handler reads its context
        await asyncio.to_thread(both_requests_in.wait, 5)
        return resolver.get_security_context().user_name.content

    return app


def test_the_context_reaches_a_handler_running_on_a_worker_thread() -> None:
    with TestClient(an_app(threading.Barrier(2))) as client:
        response = client.get("/worker-thread", headers={"x-user": "jane"})

    assert response.json() == "jane"


def test_concurrent_requests_do_not_see_each_other_s_context() -> None:
    with TestClient(an_app(threading.Barrier(2))) as client, ThreadPoolExecutor(max_workers=2) as pool:
        jane = pool.submit(client.get, "/event-loop", headers={"x-user": "jane"})
        john = pool.submit(client.get, "/event-loop", headers={"x-user": "john"})

        assert (jane.result().json(), john.result().json()) == ("jane", "john")
