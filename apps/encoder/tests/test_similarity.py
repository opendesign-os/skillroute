import numpy as np

from src.domain.services.similarity import overlap


def unit(*values: float) -> np.ndarray:
    vector = np.asarray(values, dtype=np.float32)
    return vector / np.linalg.norm(vector)


def test_relevance_to_the_query_is_not_overlap():
    matrix = overlap(unit(1, 0, 0), np.stack([unit(1, 1, 0), unit(1, 0, 1)]))
    assert abs(matrix[0, 1]) < 1e-6
    assert abs(matrix[0, 0] - 1) < 1e-6


def test_same_direction_outside_the_query_overlaps():
    assert overlap(unit(1, 0, 0), np.stack([unit(1, 1, 0), unit(2, 1, 0)]))[0, 1] > 0.99


def test_missing_vector_overlaps_nothing():
    matrix = overlap(unit(1, 0, 0), np.stack([unit(0, 1, 0), np.zeros(3, dtype=np.float32)]))
    assert matrix[1].tolist() == [0.0, 0.0]
