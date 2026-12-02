from encoder.api.dependencies import Service
from encoder.models import Health


async def health(encoder: Service) -> Health:
    return await encoder.status()
