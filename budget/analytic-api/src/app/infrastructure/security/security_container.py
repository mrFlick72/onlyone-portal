from app.infrastructure.security.context_var_security_context_resolver import (
    ContextVarSecurityContextResolver,
)
from dependency_injector import containers, providers


class SecurityConfigContainer(containers.DeclarativeContainer):

    security_context_resolver = providers.Singleton(
        ContextVarSecurityContextResolver,
    )
