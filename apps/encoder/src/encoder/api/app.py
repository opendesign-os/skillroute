from importlib.metadata import version

import grpc
import openai
from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse
from qdrant_client.http.exceptions import ApiException

from encoder.api.routes import router
from encoder.service.encoder import Encoder, UnknownModel


def create(encoder: Encoder) -> FastAPI:
    app = FastAPI(title="skillroute encoder", version=version("skillroute-encoder"))
    app.state.encoder = encoder
    app.include_router(router)

    @app.exception_handler(UnknownModel)
    async def unknown(request: Request, error: UnknownModel) -> JSONResponse:
        return JSONResponse(status_code=404, content={"detail": str(error)})

    @app.exception_handler(openai.APIError)
    async def model_failed(request: Request, error: openai.APIError) -> JSONResponse:
        return JSONResponse(status_code=502, content={"detail": f"召回模型调用失败：{error}"})

    @app.exception_handler(ApiException)
    async def store_failed(request: Request, error: ApiException) -> JSONResponse:
        return JSONResponse(status_code=502, content={"detail": f"向量库调用失败：{error}"})

    @app.exception_handler(grpc.aio.AioRpcError)
    async def store_unreachable(request: Request, error: grpc.aio.AioRpcError) -> JSONResponse:
        return JSONResponse(
            status_code=502, content={"detail": f"向量库调用失败：{error.code().name} {error.details()}"}
        )

    return app
