# VMAF Histogram

Create histogram image from ffmpeg VMAF logfile.

## Usage

### Distributable

Drag log files onto binary distributable.

OR

```shell
/path/to/binary [OPTIONS] [FILE1] [FILE2]...
```

### Source

```shell
go run log2histogram.go [OPTIONS] [FILE1] [FILE2]...
```

### Options

```
-font
      Path to TTF font.
-height
      Image width in pixels. (default 540)
-logfile
      Path to log file.
-theme
      Theme colors to use. (default "blue")
-verbose
      Verbose logging.
-width
      Image width in pixels. (default 960)
```

## TODO

- Handle logfile read errors.
- Config
  - Add config file support.

## Issues

- Values of 1 not visible due to log display.
- Text size issue for low number of columns (~10).
