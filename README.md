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
- Logging
  - Make level a fixed width field.
  - Add file and line number as debug context.
  - Change date format to use - as seperator.
  - Set appropriate default log level.
- CLI
  - Allow log level to be specified.
  - Allow image size to be specified.
- Config
  - Add config file support.

## Issues

- Values of 1 not visible due to log display.
- Text size issue for low number of columns (~10).
