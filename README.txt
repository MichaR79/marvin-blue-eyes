Marvin Blue Eyes 0.1.3

Replace main.go, addon.json and the PNG files in assets/ with the contents of this package.
The home-face artwork is preserved at 480x480. Turn frames use 320x320 to reduce decoded
frame memory and drawing cost.

Animation: listening 10 fps (6 frames), thinking 10 fps (12-frame blink cycle),
replying 10 fps (6 frames). The thinking cycle is intentionally distinct and repeats
once every 1.2 seconds.
