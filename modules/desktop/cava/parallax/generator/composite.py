from pathlib import Path

import cv2
import numpy as np


def read_layer(path: Path):
    image = cv2.imread(str(path), cv2.IMREAD_UNCHANGED)
    if image is None:
        raise ValueError(f"Could not read parallax layer: {path}")

    if image.ndim != 3 or image.shape[2] not in (3, 4):
        raise ValueError(
            f"Expected a BGR or BGRA image for layer {path}, got shape {image.shape}"
        )

    color = image[:, :, :3].astype(np.float32)
    if image.shape[2] == 4:
        alpha = image[:, :, 3].astype(np.float32) / 255.0
    else:
        alpha = np.ones(image.shape[:2], dtype=np.float32)

    return color, alpha


def shift_layer(color, alpha, offset, canvas_width: int, canvas_height: int):
    offset_x, offset_y = (float(offset[0]), float(offset[1]))
    if offset_x == 0.0 and offset_y == 0.0:
        return color, alpha

    transform = np.float32(
        [
            [1.0, 0.0, offset_x],
            [0.0, 1.0, offset_y],
        ]
    )

    premultiplied = color * alpha[:, :, None]
    shifted_alpha = cv2.warpAffine(
        alpha,
        transform,
        (canvas_width, canvas_height),
        flags=cv2.INTER_LINEAR,
        borderMode=cv2.BORDER_CONSTANT,
        borderValue=0,
    )
    shifted_premultiplied = cv2.warpAffine(
        premultiplied,
        transform,
        (canvas_width, canvas_height),
        flags=cv2.INTER_LINEAR,
        borderMode=cv2.BORDER_CONSTANT,
        borderValue=(0, 0, 0),
    )

    shifted_color = np.zeros_like(shifted_premultiplied)
    visible = shifted_alpha > 1e-6
    shifted_color[visible] = (
        shifted_premultiplied[visible] / shifted_alpha[visible, None]
    )

    return shifted_color, shifted_alpha


def blend_layer(destination, source, alpha, blend_mode: str):
    normalized_mode = blend_mode.casefold()

    if normalized_mode == "normal":
        blended = source
    elif normalized_mode == "screen":
        blended = 255.0 - ((255.0 - destination) * (255.0 - source) / 255.0)
    else:
        raise ValueError(
            f"Unsupported blend mode in static compositor: {blend_mode}. "
            "Supported modes: Normal, Screen."
        )

    alpha = np.clip(alpha[:, :, None], 0.0, 1.0)
    result = destination * (1.0 - alpha) + blended * alpha
    return np.clip(result, 0.0, 255.0).astype(np.uint8)


def compose_layers(
    layers_directory: Path,
    layer_specs: list[dict],
    included_names: set[str] | None = None,
):
    active_layers = [
        layer
        for layer in layer_specs
        if layer.get("enabled", True)
        and (included_names is None or layer["name"] in included_names)
    ]
    active_layers.sort(key=lambda layer: layer["z_index"])

    if not active_layers:
        raise ValueError("No enabled layers selected for static composition")

    first_color, first_alpha = read_layer(layers_directory / active_layers[0]["file"])
    height, width = first_alpha.shape
    canvas = np.zeros((height, width, 3), dtype=np.uint8)

    for layer in active_layers:
        source, alpha = read_layer(layers_directory / layer["file"])

        if source.shape[:2] != (height, width):
            raise ValueError(
                f"Layer {layer['name']} has dimensions {source.shape[1]}x"
                f"{source.shape[0]}, expected {width}x{height}"
            )

        source, alpha = shift_layer(
            source,
            alpha,
            layer.get("offset", [0.0, 0.0]),
            width,
            height,
        )
        alpha *= float(layer.get("opacity", 1.0))

        canvas = blend_layer(
            canvas,
            source,
            alpha,
            layer.get("blend_mode", "Normal"),
        )

    return canvas
