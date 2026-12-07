import cv2
import numpy as np


def generate_fog(height: int, width: int):
    rng = np.random.default_rng(42)
    noise_height = max(1, height // 16)
    noise_width = max(1, width // 16)

    noise = rng.normal(
        128,
        55,
        (noise_height, noise_width),
    ).astype(np.float32)

    fog_cloud = cv2.resize(
        noise,
        (width, height),
        interpolation=cv2.INTER_CUBIC,
    )
    fog_cloud = cv2.GaussianBlur(
        fog_cloud,
        (0, 0),
        sigmaX=45,
        sigmaY=20,
    )
    fog_cloud = np.clip((fog_cloud - 115) * 2.2, 0, 140).astype(np.uint8)

    vertical_gradient = np.zeros(height, dtype=np.float32)
    y1 = int(height * 0.55)
    y2 = int(height * 0.78)

    if y2 > y1:
        vertical_gradient[y1:y2] = np.linspace(0.0, 1.0, y2 - y1)
    vertical_gradient[y2:] = 1.0

    fog_alpha = (fog_cloud.astype(np.float32) * vertical_gradient[:, None]).astype(
        np.uint8
    )

    fog_image = np.full(
        (height, width, 3),
        (225, 215, 205),
        dtype=np.uint8,
    )

    return np.dstack([fog_image, fog_alpha])
