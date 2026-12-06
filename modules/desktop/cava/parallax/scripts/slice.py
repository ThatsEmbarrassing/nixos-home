import os

import cv2
import numpy as np

src = os.environ["src"]
out = os.environ["out"]
sky_src = os.environ.get("sky_src")

img = cv2.imread(src)
gray = cv2.cvtColor(img, cv2.COLOR_BGR2GRAY)
h, w = gray.shape

if sky_src and os.path.exists(sky_src):
    sky_raw = cv2.imread(sky_src)
    sh, sw = sky_raw.shape[:2]

    new_h = int(sh * (w / sw))
    sky_resized = cv2.resize(sky_raw, (w, new_h), interpolation=cv2.INTER_CUBIC)

    y_offset = max(0, min(new_h - h, int((new_h - h) * 0.65)))
    sky = sky_resized[y_offset : y_offset + h, :]
else:
    sky = cv2.resize(img[: int(h * 0.48), :], (w, h), interpolation=cv2.INTER_CUBIC)

cv2.imwrite(f"{out}/sky.png", sky)


clean = cv2.medianBlur(gray, 5)
sobel_y = np.abs(cv2.Sobel(clean, cv2.CV_64F, 0, 1, ksize=3))
sobel_y = cv2.GaussianBlur(sobel_y, (5, 3), 0)

start_y = int(h * 0.50)
ridge_y = np.full(w, h, dtype=np.float32)

for x in range(w):
    col = sobel_y[start_y:, x]
    edges = np.where(col > 16)[0]
    if len(edges) > 0:
        ridge_y[x] = start_y + edges[0]

valid = ridge_y < h
if np.any(valid):
    ridge_y = np.interp(np.arange(w), np.where(valid)[0], ridge_y[valid]).astype(
        np.float32
    )

padded = np.pad(ridge_y, 8, mode="edge")
windows = np.lib.stride_tricks.sliding_window_view(padded, 17)
ridge_y = np.median(windows, axis=1).astype(np.float32)
ridge_y = cv2.GaussianBlur(ridge_y.reshape(1, -1), (7, 1), 0).flatten()

ridge_y += 5.3

y_grid = np.arange(h)[:, None]
alpha = (np.clip((y_grid - ridge_y[None, :] + 1.0) / 2.0, 0.0, 1.0) * 255.0).astype(
    np.uint8
)

kernel = cv2.getStructuringElement(cv2.MORPH_ELLIPSE, (7, 7))
alpha = cv2.erode(alpha, kernel, iterations=1)
alpha = cv2.GaussianBlur(alpha, (3, 3), 0)

rgba = np.dstack([img, alpha])
edge_mask = (alpha > 0) & (alpha < 255)
factor = ((alpha[edge_mask].astype(np.float32) / 255.0) ** 1.5)[:, None]
rgba[edge_mask, :3] = (rgba[edge_mask, :3].astype(np.float32) * factor).astype(np.uint8)

cv2.imwrite(f"{out}/mountains.png", rgba)

rng = np.random.default_rng(42)
noise = rng.normal(128, 55, (h // 16, w // 16)).astype(np.float32)
fog_cloud = cv2.resize(noise, (w, h), interpolation=cv2.INTER_CUBIC)
fog_cloud = cv2.GaussianBlur(fog_cloud, (0, 0), sigmaX=45, sigmaY=20)
fog_cloud = np.clip((fog_cloud - 115) * 2.2, 0, 140).astype(np.uint8)

vert_grad = np.zeros(h, dtype=np.float32)
y1, y2 = int(h * 0.55), int(h * 0.78)
vert_grad[y1:y2] = np.linspace(0.0, 1.0, y2 - y1)
vert_grad[y2:] = 1.0

fog_alpha = (fog_cloud.astype(np.float32) * vert_grad[:, None]).astype(np.uint8)
fog_img = np.full((h, w, 3), (225, 215, 205), dtype=np.uint8)
cv2.imwrite(f"{out}/fog.png", np.dstack([fog_img, fog_alpha]))
