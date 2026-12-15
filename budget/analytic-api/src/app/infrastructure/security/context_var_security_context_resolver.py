from contextvars import ContextVar

from app.infrastructure.security.model import SecurityContext
from app.infrastructure.security.security_context_resolver import (
    SecurityContextResolver,
)


class ContextVarSecurityContextResolver(SecurityContextResolver):
    """Keeps the security context of the current request.

    A ContextVar, not a thread-local: concurrent requests share the event loop
    thread, and a sync handler runs on a worker thread that gets a copy of the
    request's context."""

    def __init__(self) -> None:
        self._context: ContextVar[SecurityContext] = ContextVar("security_context")

    def get_security_context(self) -> SecurityContext:
        return self._context.get()

    def set_security_context(self, security_context: SecurityContext) -> None:
        self._context.set(security_context)
