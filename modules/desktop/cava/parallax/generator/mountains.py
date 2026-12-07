import cv2
import numpy as np
from numpy.lib.stride_tricks import sliding_window_view


def generate_mountains(wallpaper):
    gray = cv2.cvtColor(wallpaper, cv2.COLOR_BGR2GRAY)
    height, width = gray.shape

    clean = cv2.medianBlur(gray, 5)
    sobel_y = np.abs(cv2.Sobel(clean, cv2.CV_64F, 0, 1, ksize=3))
    sobel_y = cv2.GaussianBlur(sobel_y, (5, 3), 0)

    start_y = int(height * 0.50)
    ridge_y = np.full(width, height, dtype=np.float32)

    for x in range(width):
        column = sobel_y[start_y:, x]
        edges = np.where(column > 16)[0]
        if len(edges) > 0:
            ridge_y[x] = start_y + edges[0]

    valid = ridge_y < height
    if np.any(valid):
        ridge_y = np.interp(
            np.arange(width),
            np.where(valid)[0],
            ridge_y[valid],
        ).astype(np.float32)
    else:
        # Fallback for images where the edge detector finds no ridge.
        ridge_y.fill(height * 0.68)

    padded = np.pad(ridge_y, 8, mode="edge")
    windows = sliding_window_view(padded, 17)
    ridge_y = np.median(windows, axis=1).astype(np.float32)
    ridge_y = cv2.GaussianBlur(
        ridge_y.reshape(1, -1),
        (7, 1),
        0,
    ).flatten()

    ridge_y += 5.3

    y_grid = np.arange(height)[:, None]
    alpha = (np.clip((y_grid - ridge_y[None, :] + 1.0) / 2.0, 0.0, 1.0) * 255.0).astype(
        np.uint8
    )

    kernel = cv2.getStructuringElement(cv2.MORPH_ELLIPSE, (7, 7))
    alpha = cv2.erode(alpha, kernel, iterations=1)
    alpha = cv2.GaussianBlur(alpha, (3, 3), 0)

    rgba = np.dstack([wallpaper.copy(), alpha])

    # Keep the edge treatment from the original generator to avoid changing
    # the existing mountain cut-out more than necessary during refactoring.
    edge_mask = (alpha > 0) & (alpha < 255)
    factor = ((alpha[edge_mask].astype(np.float32) / 255.0) ** 1.5)[:, None]
    rgba[edge_mask, :3] = (rgba[edge_mask, :3].astype(np.float32) * factor).astype(
        np.uint8
    )

    return rgba
