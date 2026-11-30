from src.api.dependencies.encoder import Service
from src.schemas.health import Health


async def health(encoder: Service) -> Health:
    return Health(**await encoder.status())
