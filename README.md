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

## TODO

- Handle logfile read errors.
- Config
  - Add config file support.

## Issues

- Values of 1 not visible due to log display.
- Text size issue for low number of columns (~10).
