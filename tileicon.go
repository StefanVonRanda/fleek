package main

type pixelCanvas struct {
	w, h int
	px   []RGB
}

func newPixelCanvas(width, height int, background RGB) *pixelCanvas {
	canvas := &pixelCanvas{w: width, h: height, px: make([]RGB, width*height)}
	canvas.rect(0, 0, width, height, background)
	return canvas
}

func (p *pixelCanvas) set(x, y int, color RGB) {
	if x < 0 || y < 0 || x >= p.w || y >= p.h {
		return
	}
	p.px[y*p.w+x] = color
}

func (p *pixelCanvas) rect(x, y, width, height int, color RGB) {
	for row := y; row < y+height; row++ {
		for column := x; column < x+width; column++ {
			p.set(column, row, color)
		}
	}
}

func (p *pixelCanvas) blit(canvas *Canvas, x, y int) {
	for row := 0; row < p.h; row += 2 {
		for column := 0; column < p.w; column++ {
			top := p.px[row*p.w+column]
			bottom := top
			if row+1 < p.h {
				bottom = p.px[(row+1)*p.w+column]
			}
			canvas.put(x+column, y+row/2, "▀", top, bottom)
		}
	}
}

func drawTileArt(canvas *Canvas, x, y, width, height int, entry Entry, fill RGB) {
	style := styleFor(entry)
	background := blend(fill, style.color, 0.13)
	canvas.fillRect(x, y, width, height, background)
	if width < 10 || height*2 < 6 {
		canvas.centerText(x, y+height/2, width, style.icon, style.color, background)
		return
	}
	iconWidth, iconHeight := 12, 10
	if entry.Kind == "folder" {
		iconWidth = 14
	}
	maxWidth := width - 2
	if iconWidth > maxWidth {
		iconWidth = maxWidth
	}
	maxHeight := height*2 - 2
	if maxHeight < iconHeight {
		maxHeight = height * 2
	}
	if iconHeight > maxHeight {
		iconHeight = maxHeight
	}
	iconX := x + (width-iconWidth)/2
	iconY := y + (height-iconHeight/2)/2
	if entry.Kind == "folder" {
		drawFolderTile(style, iconWidth, iconHeight, background).blit(canvas, iconX, iconY)
		return
	}
	pageFill := blend(background, style.color, 0.30)
	tile, labelRow, labelWidth := drawFileTile(style, iconWidth, iconHeight, background, pageFill)
	tile.blit(canvas, iconX, iconY)
	canvas.centerText(iconX+1, iconY+labelRow, labelWidth, style.label, colText, pageFill)
}

func drawFolderTile(style kindStyle, width, height int, background RGB) *pixelCanvas {
	tile := newPixelCanvas(width, height, background)
	accent := style.color
	tabRows := 2
	if height <= 6 {
		tabRows = 1
	}
	tabWidth := width * 3 / 5
	if tabWidth < 4 {
		tabWidth = width - 2
	}
	if tabWidth > width-2 {
		tabWidth = width - 2
	}
	tile.rect(0, 0, tabWidth, tabRows, blend(accent, background, 0.10))
	tile.rect(0, tabRows, width, height-tabRows, accent)
	shadeRows := 2
	if height < 9 {
		shadeRows = 1
	}
	tile.rect(0, height-shadeRows, width, shadeRows, blend(accent, background, 0.38))
	tile.rect(0, height-1, width, 1, blend(accent, background, 0.55))
	tile.set(0, 0, background)
	tile.set(0, height-1, background)
	tile.set(width-1, height-1, background)
	return tile
}

func drawFileTile(style kindStyle, width, height int, background, pageFill RGB) (*pixelCanvas, int, int) {
	tile := newPixelCanvas(width, height, background)
	fold := 3
	if width < 10 || height < 6 {
		fold = 2
	}
	cutAt := func(row int) int {
		offset := row
		if offset > fold {
			offset = fold
		}
		return width - fold + offset
	}
	for row := 0; row < height; row++ {
		tile.rect(0, row, cutAt(row), 1, pageFill)
	}
	border := blend(style.color, RGB{255, 255, 255}, 0.45)
	flap := blend(pageFill, style.color, 0.55)
	tile.rect(0, 0, cutAt(0), 1, border)
	tile.rect(0, height-1, width, 1, border)
	tile.rect(0, 0, 1, height, border)
	tile.rect(width-1, fold, 1, height-fold, border)
	for row := 0; row < fold; row++ {
		tile.set(width-fold+row, row, border)
	}
	for row := 1; row < fold; row++ {
		tile.rect(width-fold, row, row, 1, flap)
	}
	rows := height / 2
	labelRow := (rows - 1) / 2
	labelWidth := cutAt(labelRow) - 1
	return tile, labelRow, labelWidth
}
