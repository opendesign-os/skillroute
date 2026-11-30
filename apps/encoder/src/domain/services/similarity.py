import numpy as np


def residual(vectors: np.ndarray, query: np.ndarray) -> np.ndarray:
    rests = vectors - np.outer(vectors @ query, query)
    norms = np.linalg.norm(rests, axis=1, keepdims=True)
    return np.divide(rests, norms, out=np.zeros_like(rests), where=norms > 1e-6)


def overlap(query: np.ndarray, vectors: np.ndarray) -> np.ndarray:
    rests = residual(vectors, query)
    return rests @ rests.T
