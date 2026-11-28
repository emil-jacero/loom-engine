"""PROTOTYPE, throwaway: a module function that returns a Service."""
from pathlib import Path

from dagger import function, object_type
from dagger_clients.core import File, Service, core

SERVER = (Path(__file__).parent / "server.py").read_text()


@object_type
class Page:
    def _base(self, bundle: File, cb_url: str, token: str):
        return (
            core().container().from_("python:3-slim")
            .with_file("/in/bundle.json", bundle)
            .with_new_file("/app/server.py", SERVER)
            .with_env_variable("CB_URL", cb_url)
            .with_env_variable("TOKEN", token)
            .with_exposed_port(8000)
        )

    @function
    def serve(self, bundle: File, cb: Service, cb_port: int, token: str) -> Service:
        """H2a: host listener passed as a Service argument."""
        return (self._base(bundle, f"http://cb:{cb_port}/result", token)
                .with_service_binding("cb", cb)
                .as_service(args=["python", "/app/server.py"]))

    @function
    def serve_direct(self, bundle: File, cb_url: str, token: str) -> Service:
        """H2b: container calls a host address directly."""
        return (self._base(bundle, cb_url, token)
                .as_service(args=["python", "/app/server.py"]))
