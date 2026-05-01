package main

import (
	"bufio"
	"errors"
	"flag"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log/slog"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/goki/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/math/fixed"
)

type themeColors struct {
	axis       color.RGBA
	background color.RGBA
	bar        color.RGBA
	barOutline color.RGBA
	font       color.RGBA
	gridlines  color.RGBA
}

type theme struct {
	font   []byte
	colors themeColors
}

func main() {
	setupLogging(slog.LevelInfo, "")

	var imageWidth *int = flag.Int("width", 960, "Image width in pixels.")
	var imageHeight *int = flag.Int("height", 540, "Image width in pixels.")
	var logFile *string = flag.String("logfile", "", "Path to log file.")
	var logVerbose *bool = flag.Bool("verbose", false, "Verbose logging.")
	var themeName *string = flag.String("theme", "blue", "Theme colors to use.")
	var fontPath *string = flag.String("font", "", "Path to TTF font.")
	flag.Parse()

	var logLevel slog.Level
	if *logVerbose {
		logLevel = slog.LevelDebug
	} else {
		logLevel = slog.LevelInfo
	}
	setupLogging(logLevel, *logFile)

	slog.Info("starting")
	slog.Debug("run arguments", "arguments", os.Args)

	if len(flag.Args()) < 1 {
		slog.Error("Requires file path as positional argument.")
		os.Exit(1)
	}

	var imageTheme theme
	var err error
	imageTheme, err = loadTheme(*themeName, *fontPath)
	if err != nil {
		slog.Error("Error initializing theme: " + err.Error())
		os.Exit(1)
	}

	for _, vmafLogPath := range flag.Args() {
		_, err := os.Stat(vmafLogPath)
		if err != nil {
			slog.Error("file not found", slog.String("path", vmafLogPath))
			continue
		}
		slog.Info("processing vmaf log", slog.String("path", vmafLogPath))
		var imageFilePath string = strings.TrimSuffix(vmafLogPath, filepath.Ext(vmafLogPath)) + ".png"

		var vmafRawValues []float32
		readLogValues(vmafLogPath, &vmafRawValues)
		var histogramRawValues []int = make([]int, len(vmafRawValues))
		for i, v := range vmafRawValues {
			histogramRawValues[i] = int(math.Round(float64(v)))
		}

		var histogramValues map[int]int = aggregateHistogramValues(histogramRawValues)
		slog.Debug("histogram data", "values", histogramValues)

		var histogramImage *image.RGBA = image.NewRGBA(image.Rectangle{
			image.Point{0, 0},
			image.Point{*imageWidth, *imageHeight},
		})
		drawHistogram(
			histogramImage,
			histogramValues,
			strings.TrimSuffix(filepath.Base(vmafLogPath), filepath.Ext(vmafLogPath)),
			imageTheme,
		)

		f, _ := os.Create(imageFilePath)
		png.Encode(f, histogramImage)
	}
	slog.Info("completed")
}

func setupLogging(logLevel slog.Level, filePath string) {
	var handlerOpts slog.HandlerOptions = slog.HandlerOptions{Level: logLevel, AddSource: logLevel < slog.LevelInfo}
	var multiHandler *slog.MultiHandler
	var handlers []slog.Handler

	handlers = append(handlers, slog.NewTextHandler(os.Stdout, &handlerOpts))
	// Setup Stdout logger first for use in this function
	slog.SetDefault(slog.New(handlers[0]))

	if filePath != "" {
		f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			slog.Error("error writing logs", slog.String("err", err.Error()))
		} else {
			handlers = append(handlers, slog.NewTextHandler(f, &handlerOpts))
		}
	}

	multiHandler = slog.NewMultiHandler(handlers...)
	slog.SetDefault(slog.New(multiHandler))
}

func loadTheme(themeName string, fontPath string) (theme, error) {
	var colors themeColors = themeColors{
		axis:       color.RGBA{0, 0, 0, 0xff},
		background: color.RGBA{255, 255, 255, 0xff},
		barOutline: color.RGBA{96, 96, 96, 0xff},
		font:       color.RGBA{0, 0, 0, 0xff},
		gridlines:  color.RGBA{64, 64, 64, 0xff},
	}
	switch tn := themeName; tn {
	case "blue":
		colors.bar = color.RGBA{32, 128, 224, 0xff}
	case "orange":
		colors.bar = color.RGBA{255, 192, 32, 0xff}
	default:
		return theme{}, errors.New("theme " + tn + " not found")
	}

	var fontBytes []byte
	var err error
	if fontPath != "" {
		fontBytes, err = os.ReadFile(fontPath)
		if err != nil {
			return theme{}, err
		}
	} else {
		fontBytes = goregular.TTF
	}

	return theme{
		font:   fontBytes,
		colors: colors,
	}, nil
}

// Read VMAF values from logfile
func readLogValues(filePath string, logValues *[]float32) {
	file, err := os.Open(filePath)
	if err != nil {
		slog.Error("error opening file", slog.String("path", filePath), slog.String("message", err.Error()))
		// TODO error handling
		return
	}
	defer file.Close()

	var re *regexp.Regexp = regexp.MustCompile(`.*vmaf="(\d+.\d+)"`)
	var scanner *bufio.Scanner = bufio.NewScanner(file)
	for scanner.Scan() {
		var line string = scanner.Text()
		var matches []string = re.FindStringSubmatch(line)
		if matches != nil {
			value, _ := strconv.ParseFloat(matches[1], 32)
			*logValues = append(*logValues, float32(value))
		}
	}

	if err := scanner.Err(); err != nil {
		slog.Error("error reading file", slog.String("path", filePath), slog.String("message", err.Error()))
		// TODO error handling
	}
}

// Create ranged list of histogram values
func aggregateHistogramValues(inputValues []int) map[int]int {
	var min int = slices.Min(inputValues)
	var max int = slices.Max(inputValues)

	// Create values map
	var rangeMin int = (int(min / 10)) * 10
	var rangeMax int = (int(max/10)+1)*10 - 10
	var aggValues map[int]int = make(map[int]int)
	for i := rangeMin; i <= rangeMax; i++ {
		aggValues[i] = 0
	}
	// Add values to map
	for _, v := range inputValues {
		aggValues[v]++
	}

	return aggValues
}

func maxFontSizeFitWidth(width int, text string, ttfFont *truetype.Font) int {
	var fontSizeMin int = 6
	var fontSize int
	var i int = fontSizeMin
	for {
		var face font.Face = truetype.NewFace(ttfFont, &truetype.Options{Size: float64(i)})
		var textWidth int = font.MeasureString(face, text).Ceil()
		if textWidth >= width {
			break
		}
		fontSize = i
		var estimatedSize int = i * width / textWidth
		if estimatedSize > i+2 {
			i = estimatedSize - 1
		} else {
			i++
		}
	}
	return fontSize
}

func drawHistogram(img *image.RGBA, data map[int]int, title string, imageTheme theme) {
	var marginPct int = 5
	var imageSize image.Point = img.Bounds().Size()
	var imageMargin int = int(math.Round(float64(min(imageSize.X, imageSize.Y)*marginPct) / 100))
	var graphBounds image.Rectangle = image.Rect(
		imageMargin, imageMargin,
		imageSize.X-imageMargin, imageSize.Y-imageMargin,
	)

	var graphValueMax int = 0
	for _, v := range data {
		if v > graphValueMax {
			graphValueMax = v
		}
	}

	var graphNumRows int = int(math.Ceil(math.Log10(float64(graphValueMax))))
	var graphNumCols int = len(data)

	var axisLineWidth int = 2
	var axisYLabelWidthMaxPct int = 10
	// Calculate font size and Y axis label width
	// Assume Y width is maximum, then fit font size to X, then calculate actual Y label width using font size.
	ttfFont, _ := truetype.Parse(imageTheme.font)
	// Slightly undersize text fit
	var fontSize int = int(math.Floor(float64(maxFontSizeFitWidth(
		int(float64((graphBounds.Size().X-axisLineWidth)*(100-axisYLabelWidthMaxPct))/100/float64(graphNumCols)),
		"100",
		ttfFont,
	)) * 0.98))
	var face font.Face = truetype.NewFace(ttfFont, &truetype.Options{Size: float64(fontSize)})
	var axisYLabelWidth = font.MeasureString(
		face,
		strconv.Itoa(int(math.Ceil(math.Pow(float64(10), float64(graphNumRows))))),
	).Ceil()
	// Pad width by a half character
	var axisYLabelPadding int = (font.MeasureString(face, "0") / 2).Ceil()
	axisYLabelWidth += axisYLabelPadding
	labelBounds, _ := font.BoundString(face, "100")
	var axisXLabelHeight int = (labelBounds.Max.Y - labelBounds.Min.Y).Ceil() + 1

	draw.Draw(img, img.Bounds(), &image.Uniform{imageTheme.colors.background}, image.Point{}, draw.Src)

	textDrawer := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.Black),
		Face: face,
	}

	// Draw title
	var titleWidth int = font.MeasureString(face, title).Ceil()
	textDrawer.Dot = fixed.P((graphBounds.Size().X-titleWidth)/2+imageMargin, graphBounds.Min.Y+axisXLabelHeight)
	textDrawer.DrawString(title)

	// Draw axis lines
	var graphColWidth int = (graphBounds.Size().X - axisYLabelWidth - axisLineWidth) / graphNumCols
	// TODO Investigate font Y padding below "j" character instead of fitting a magic number.
	var chartBounds = image.Rect(
		graphBounds.Min.X+axisYLabelWidth+axisLineWidth,
		graphBounds.Min.Y+int(math.Round(float64(axisXLabelHeight)*1.75)), // room for title using same font
		graphBounds.Min.X+axisYLabelWidth+axisLineWidth+(graphColWidth*graphNumCols),
		graphBounds.Max.Y-axisXLabelHeight-axisLineWidth,
	)
	draw.Draw(img, image.Rect(
		chartBounds.Min.X-axisLineWidth,
		chartBounds.Min.Y,
		chartBounds.Min.X,
		chartBounds.Max.Y+axisLineWidth,
	), &image.Uniform{imageTheme.colors.axis}, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(
		chartBounds.Min.X-axisLineWidth,
		chartBounds.Max.Y,
		chartBounds.Max.X,
		chartBounds.Max.Y+axisLineWidth,
	), &image.Uniform{imageTheme.colors.axis}, image.Point{}, draw.Src)
	// Draw gridlines
	var gridLineWidth = 1
	var graphRowHeight float64 = float64(chartBounds.Size().Y) / float64(graphNumRows)
	for i := range graphNumRows {
		var yOffset int = int(math.Floor(graphRowHeight * float64(i)))
		draw.Draw(img, image.Rect(
			chartBounds.Min.X,
			chartBounds.Min.Y+yOffset,
			chartBounds.Max.X,
			chartBounds.Min.Y+yOffset+gridLineWidth,
		), &image.Uniform{imageTheme.colors.gridlines}, image.Point{}, draw.Src)
	}

	// Create list of sorted keys
	dataKeys := make([]int, 0, len(data))
	for k := range data {
		dataKeys = append(dataKeys, k)
	}
	sort.Ints(dataKeys)
	// Draw axis labels
	for i := range graphNumCols {
		var text string = strconv.Itoa(dataKeys[i])
		var textWidth int = font.MeasureString(textDrawer.Face, text).Ceil()
		textDrawer.Dot = fixed.P(
			chartBounds.Min.X+(i*graphColWidth)+((graphColWidth-textWidth)/2),
			chartBounds.Max.Y+axisLineWidth+axisXLabelHeight,
		)
		textDrawer.DrawString(text)
	}
	var graphYAxisValue int = int(math.Ceil(math.Pow(float64(10), float64(graphNumRows))))
	var graphYAxisValueMax int = graphYAxisValue
	for i := range graphNumRows {
		var text string = strconv.Itoa(graphYAxisValue)
		var textWidth int = font.MeasureString(textDrawer.Face, text).Ceil()
		textDrawer.Dot = fixed.P(
			chartBounds.Min.X-textWidth-axisYLabelPadding,
			chartBounds.Min.Y+int(float64(i)*graphRowHeight)+axisXLabelHeight/2,
		)
		textDrawer.DrawString(text)
		graphYAxisValue /= 10
	}

	// Draw chart bars
	// TODO this computes all bar heights, pre-compute instead of calculating multiple times.
	if !graphValuesDistinguishable(slices.Collect(maps.Values(data)), graphYAxisValueMax, chartBounds.Size().Y) {
		slog.Warn("graph height inadequate to distinguish values")
	}
	var barOutlineSize int = 1
	for i := range graphNumCols {
		var barHeight int = calcBarHeight(data[dataKeys[i]], graphYAxisValueMax, chartBounds.Size().Y)
		var barBounds image.Rectangle = image.Rect(
			chartBounds.Min.X+(i*graphColWidth),
			chartBounds.Min.Y+(chartBounds.Size().Y-barHeight),
			chartBounds.Min.X+((i+1)*graphColWidth),
			chartBounds.Max.Y,
		)
		draw.Draw(img, barBounds, &image.Uniform{imageTheme.colors.barOutline}, image.Point{}, draw.Src)
		var barFillWidth int = max(barBounds.Dx()-2*barOutlineSize, 0)
		var barFillHeight int = max(barBounds.Dy()-barOutlineSize, 0)
		if barFillWidth > 0 && barFillHeight > 0 {
			draw.Draw(img, image.Rect(
				barBounds.Min.X+barOutlineSize,
				barBounds.Min.Y+barOutlineSize,
				barBounds.Max.X-barOutlineSize,
				barBounds.Max.Y,
			), &image.Uniform{imageTheme.colors.bar}, image.Point{}, draw.Src)
		}

	}
}

func graphValuesDistinguishable(values []int, graphMaxValue int, graphMaxHeight int) bool {
	slices.Sort(values)
	values = slices.Compact(values)
	var distinguishable = true
	var lastHeight = calcBarHeight(values[0], graphMaxValue, graphMaxHeight)
	for i := range len(values) - 1 {
		if lastHeight == calcBarHeight(values[i+1], graphMaxValue, graphMaxHeight) {
			distinguishable = false
			break
		}
	}
	return distinguishable
}

func calcBarHeight(dataValue int, maxValue int, maxHeight int) int {
	if dataValue == 0 {
		return 0
	}
	var value = float64(dataValue)
	// Add insignificant value if below log representation cutoff.
	if value == 1 {
		value += 0.1
	}
	value = math.Log10(value)
	var valuePct float64 = value / math.Log10(float64(maxValue))
	var barHeight int = int(math.Round(float64(maxHeight) * valuePct))
	if barHeight == 0 {
		slog.Warn("graph height inadequate to display value", slog.Int("dataValue", dataValue))
	}
	return barHeight
}
