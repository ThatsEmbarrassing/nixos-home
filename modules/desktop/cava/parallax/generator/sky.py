from pathlib import Path

import cv2
from common import read_bgr, resize_cover


def generate_sky(wallpaper, sky_source: Path | None):
    height, width = wallpaper.shape[:2]

    if sky_source is not None and sky_source.is_file():
        source = read_bgr(sky_source, "sky")
        return resize_cover(source, width, height, crop_y=0.65)

    # Preserve the previous fallback: stretch the upper 48% of the wallpaper
    # across the complete output canvas.
    crop_height = max(1, int(height * 0.48))
    upper_part = wallpaper[:crop_height, :]
    return cv2.resize(
        upper_part,
        (width, height),
        interpolation=cv2.INTER_CUBIC,
    )
