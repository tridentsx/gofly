# Contribute a photographic airfield

GoFly reads one stitched, equirectangular JPEG at its original resolution.
You can fly a local photo without publishing it. A contributed field adds a
menu entry, alignment settings, attribution and a lightweight preview.
The simulator reads data files only. There is no need to edit Go code or
convert a photograph to six cube faces.

## 1. Capture the view

* For a DJI Osmo 360 II, capture a full spherical still at high resolution.
  Level the camera on a narrow tripod where the pilot stands. Measure lens
  height above the ground. Aim the centre of the view across the runway at
  its midpoint. Keep the lens seam away from the approach if possible.
* Match the training strip where practical. GoFly models a flat runway
  120 m long and 10 m wide with its centre 22 m from the pilot.
  Note the real dimensions and distance for reviewers.
* Transfer the original to your computer using the
  [DJI transfer guide](https://support.dji.com/help/content?customId=01700006849&lang=en&paperDocType=ARTICLE&re=HK&spaceId=17).
  Open the photo flat. Look for one continuous horizon across the entire
  width, sky at the top and ground at the bottom. Two circles mean the
  lenses still need stitching. For RAW, dual fisheye or video, use compatible
  camera software to export a level, full 360° × 180° JPEG in sRGB.
  Bake in orientation and colour corrections before export.
* The file must be exactly twice as wide as tall, 1024–20000 pixels wide
  and at most 90 MiB. A 2:1 ratio alone cannot prove correct projection.
  Start with an 8192 × 4096 export if graphics memory is limited.
  A 16,384 × 8,192 photo takes about 512 MiB just for RGBA pixels,
  plus decoding, upload and rendering memory.

## 2. Try it privately

From an extracted Windows release in PowerShell, use the original file directly.

```powershell
.\GoFly.exe -pano "D:\Pictures\DJI_0001.JPG" -hd -circuit
```

On Linux use `./bin/gofly`, on macOS use `./GoFly.app/Contents/MacOS/GoFly`.
Direct mode uses a 1.65 m camera and centres the runway at 50% of the width.
Use a fixed pilot view. The photograph has no depth, moving water, terrain
or obstacle collisions. Aircraft and ground contact still use GoFly physics.
For example, a photo of a lake alone does not activate float physics.

## 3. Make a local field

Use `airfield.exe` on Windows, `./bin/airfield` on Linux or `./airfield` on
macOS from a GoReleaser package. These tools work independently of Kaiju.
Here is a private example using PowerShell.

```powershell
.\airfield.exe import -name "Oak Meadow" -author "Pilot" -height 1.72 -center 47.5 -overlay "D:\Pictures\DJI_0001.JPG" .\local\airfields\photo-oak-meadow
.\airfield.exe check .\local\airfields\photo-oak-meadow
.\GoFly.exe -assets .\local -menu -field photo-oak-meadow -hd
```

The path passed to `-assets` is the **parent of airfields**. Import creates
a new folder without overwriting an existing field or changing the source.
It removes JPEG APP and comment segments and any trailer, preserving the
compressed image scans. The three files are `panorama.jpg`, `field.json`
and `preview.jpg`. Keep original camera files outside Git.

## 4. Align and test

Edit `field.json` in a text editor. Use a decimal point for fractional values.

| Setting | How to choose it |
|---|---|
| `runway_center_percent` | 100 × runway midpoint pixel X ÷ image width, measured from the left. Use 0 up to but excluding 100. |
| `horizon_degrees` | 180 × (horizon pixel Y ÷ image height − 0.5), measured from the top at the runway midpoint. Positive means below centre. Limit ±30°. |
| `eye_height_m` | Lens height in metres, from 0.5 to 4. |
| `runway_overlay` | Use `true` to compare the synthetic strip with the photograph. Set `false` to show only the photographed runway. |
| `sha256` | Automatically computed from the cleaned photo. For a different image import into a fresh folder. |

For example, a runway midpoint at x=3840 in an 8192-pixel image gives
46.875%. A horizon at y=2080 in a 4096-pixel image gives +1.40625°.
After each change regenerate the preview, then restart the simulator.

```powershell
.\airfield.exe refresh .\local\airfields\photo-oak-meadow
.\GoFly.exe -assets .\local -field photo-oak-meadow -circuit -fixed-fov -hd
```

Watch a full circuit. Check both approaches, the horizon, the image seam,
wheel contact and the shadow at touchdown. Press **G** to reset on the runway,
**Space** to resume and **P** for final approach. If both ends cannot line up,
check the capture position and real dimensions. These controls adjust the
view only. They do not resize the simulated strip or correct camera roll.

## 5. Submit a pull request

1. Fork [GoFly](https://github.com/tridentsx/gofly), then clone your fork.
   Work from the repository root. For photo preparation only, Go 1.23.6+
   suffices. For the simulator, follow the [build guide](../README.md#build-and-release).
2. Use a photograph you took yourself, or include the photographer's
   written permission in the pull request. Check faces, car plates, private
   property, club permission and whether the view reveals a sensitive
   location. Removing metadata cannot hide visible details. The import
   default is `private`. Contributed fields must use
   [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) (`CC-BY-4.0`) or
   [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) (`CC0-1.0`).
   `airfield check` and CI reject any other licence. Noncommercial and
   no-derivatives licences are not accepted, because GoFly creates a resized
   preview, strips metadata and may be offered commercially.
3. Copy your tested folder into `airfields/`, update `author` and `license`
   in `field.json`, and refresh it. Alternatively, use this example for
   a new import on Linux or WSL. Substitute your own details and path.

```sh
git switch -c field/oak-meadow
go run ./cmd/airfield import -name "Oak Meadow" -author "Your credit" -license CC-BY-4.0 -height 1.72 -center 47.5 ~/Pictures/DJI_0001.JPG airfields/photo-oak-meadow
go run ./cmd/airfield refresh airfields/photo-oak-meadow
go run ./cmd/airfield check
GOFLY_RC_ASSETS="$PWD" ./desktop/run-kaiju.sh -menu -field photo-oak-meadow -hd
```

4. Use a unique `photo-` slug followed by up to 42 lowercase letters,
   numbers or hyphens, beginning with a letter or number. Stage just the
   three files and review them before pushing.

```sh
git add airfields/photo-oak-meadow
git diff --cached --stat
git commit -m "Add Oak Meadow photographic airfield"
git push -u origin field/oak-meadow
```

5. Open a pull request to `tridentsx/gofly:main`. On your first pull
   request, sign the [contributor licence agreement](../CLA.md) by replying
   to the CLA Assistant comment. It covers photographs as well as code. Include photographer
   credit, permission and licence, camera and export resolution, approximate
   strip dimensions, pilot offset, test platform and a screenshot showing
   alignment. Mention any mismatches. CI checks file structure, JPEG metadata,
   dimensions, checksum, calibration and preview, then tests and packages the
   simulator. Reviewers still need to judge image rights and visual alignment.

To use a field from someone else's checkout, copy its whole folder into
your local `airfields/` directory and launch with the matching `-assets`
parent. Community photographs are distributed separately from the binaries.
