package main

import (
	"math"
	"math/rand"
	"os"
	"time"
)

const (
	sTravel = iota
	sSwallow
	sCharge
	sScatter
	sHold
)

type actor struct {
	src              desktopIcon
	gx, gy           float64
	homeX, homeY     float64
	endX, endY       float64
	labelDX, labelDY float64
	labelW, labelH   float64
	scale            float64
	rot              float64
	spin             float64
	eaten            bool
	target           point
}

type particle struct {
	x, y   float64
	vx, vy float64
	life   float64
	max    float64
	sz     float64
	square bool
	color  uint32
}

type show struct {
	ov       *overlay
	view     *desktopView
	actors   []*actor
	order    []int
	step     int
	state    int
	t        float64
	chomp    float64
	fromX    float64
	fromY    float64
	toX      float64
	toY      float64
	leg      float64
	pacX     float64
	pacY     float64
	pacDir   float64
	pacR     float64
	mouth    float64
	parts    []particle
	flash    float64
	wave     float64
	glyph    float64
	escArmed bool
	done     bool
	cancel   bool
	shots    map[string]bool
	rng      *rand.Rand
}

func buildShow(ov *overlay, view *desktopView, actors []*actor) *show {
	s := &show{
		ov:     ov,
		view:   view,
		actors: actors,
		order:  nearestRoute(actors),
		glyph:  float64(desktopIconSize()),
		shots:  map[string]bool{},
		rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	if s.glyph < 32 {
		s.glyph = 48
	}
	first := actors[s.order[0]]
	s.pacX = first.homeX - 230
	s.pacY = first.homeY + s.glyph/2
	if s.pacX < float64(ov.OriginX)-30 {
		s.pacX = float64(ov.OriginX) - 100
	}
	s.pacR = math.Max(72, math.Min(104, s.glyph*1.8))
	s.pacDir = 0
	s.beginLeg()
	return s
}

func prepareActors(view *desktopView) []*actor {
	origin := point{}
	clientToScreen(view.List, &origin)
	actors := make([]*actor, 0, len(view.Icons))
	for _, ic := range view.Icons {
		gx := float64(origin.X + ic.Position.X)
		gy := float64(origin.Y + ic.Position.Y)
		glyph := float64(desktopIconSize())
		if glyph < 32 {
			glyph = 48
		}
		need := float64(len([]rune(ic.Name)))*17 + 28
		lw := math.Max(float64(ic.Label.Right-ic.Label.Left), math.Max(glyph+56, need))
		a := &actor{
			src:     ic,
			gx:      gx,
			gy:      gy,
			homeX:   gx,
			homeY:   gy,
			endX:    gx,
			endY:    gy,
			labelDX: (glyph - lw) / 2,
			labelDY: glyph + 6,
			labelW:  lw,
			labelH:  38,
			scale:   1,
		}
		if a.src.Image == nil {
			a.src.Image = fallbackGlyph(ic.Name)
		}
		actors = append(actors, a)
	}
	return actors
}

func planTargetsOn(view *desktopView, actors []*actor) {
	origin := point{}
	clientToScreen(view.List, &origin)
	area := scatterArea()
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	placed := make([]rect, 0, len(actors))
	for _, a := range actors {
		ic := a.src
		cw := ic.Bounds.Right - ic.Bounds.Left
		ch := ic.Bounds.Bottom - ic.Bounds.Top
		if cw < 48 {
			cw = 78
		}
		if ch < 48 {
			ch = 84
		}
		relX := (origin.X + ic.Position.X) - ic.Bounds.Left
		relY := (origin.Y + ic.Position.Y) - ic.Bounds.Top
		maxX := area.Right - cw
		maxY := area.Bottom - ch
		if maxX < area.Left {
			maxX = area.Left
		}
		if maxY < area.Top {
			maxY = area.Top
		}
		var pick rect
		found := false
		for try := 0; try < 280; try++ {
			x := area.Left
			y := area.Top
			spanX := int(maxX - area.Left)
			spanY := int(maxY - area.Top)
			if spanX > 0 {
				x = area.Left + int32(rng.Intn(spanX+1))
			}
			if spanY > 0 {
				y = area.Top + int32(rng.Intn(spanY+1))
			}
			farNeed := int32(130)
			gap := int32(12)
			if try > 180 {
				farNeed = 36
				gap = -8
			}
			if iabs(x-ic.Bounds.Left)+iabs(y-ic.Bounds.Top) < farNeed {
				continue
			}
			cand := rect{Left: x, Top: y, Right: x + cw, Bottom: y + ch}
			if overlaps(cand, placed, gap) {
				continue
			}
			pick = cand
			found = true
			break
		}
		if !found {
			pick = rect{
				Left:   ic.Bounds.Left + 180,
				Top:    ic.Bounds.Top + 120,
				Right:  ic.Bounds.Left + 180 + cw,
				Bottom: ic.Bounds.Top + 120 + ch,
			}
			pick = clampRect(pick, area, cw, ch)
		}
		placed = append(placed, pick)
		a.target = point{X: pick.Left + relX - origin.X, Y: pick.Top + relY - origin.Y}
		a.endX = float64(origin.X + a.target.X)
		a.endY = float64(origin.Y + a.target.Y)
	}
}

func scatterArea() rect {
	wa := workArea()
	wa.Left += 6
	wa.Top += 6
	wa.Right -= 6
	wa.Bottom -= 6
	if wa.Right-wa.Left < 200 || wa.Bottom-wa.Top < 160 {
		vs := virtualScreen()
		vs.Left += 8
		vs.Top += 8
		vs.Right -= 8
		vs.Bottom -= 48
		return vs
	}
	return wa
}

func overlaps(r rect, others []rect, gap int32) bool {
	r.Left -= gap
	r.Top -= gap
	r.Right += gap
	r.Bottom += gap
	for _, o := range others {
		if r.Left < o.Right && r.Right > o.Left && r.Top < o.Bottom && r.Bottom > o.Top {
			return true
		}
	}
	return false
}

func clampRect(r, area rect, cw, ch int32) rect {
	if r.Left < area.Left {
		r.Left = area.Left
	}
	if r.Top < area.Top {
		r.Top = area.Top
	}
	if r.Left > area.Right-cw {
		r.Left = area.Right - cw
	}
	if r.Top > area.Bottom-ch {
		r.Top = area.Bottom - ch
	}
	if r.Left < area.Left {
		r.Left = area.Left
	}
	if r.Top < area.Top {
		r.Top = area.Top
	}
	r.Right = r.Left + cw
	r.Bottom = r.Top + ch
	return r
}

func iabs(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

func nearestRoute(actors []*actor) []int {
	n := len(actors)
	used := make([]bool, n)
	order := make([]int, 0, n)
	cur := 0
	bestX := math.MaxFloat64
	for i, a := range actors {
		if a.homeX < bestX {
			bestX = a.homeX
			cur = i
		}
	}
	for len(order) < n {
		order = append(order, cur)
		used[cur] = true
		cx, cy := actors[cur].homeX, actors[cur].homeY
		next := -1
		best := math.MaxFloat64
		for i, a := range actors {
			if used[i] {
				continue
			}
			d := hypot(a.homeX-cx, a.homeY-cy)
			if d < best {
				best = d
				next = i
			}
		}
		if next < 0 {
			break
		}
		cur = next
	}
	return order
}

func (view *desktopView) lockTargets(actors []*actor) {
	view.setAutoArrange(false)
	view.setSnapToGrid(false)
	setPersistedSnap(false)
	for _, a := range actors {
		view.setItemPos(a.src.Index, a.target)
	}
	origin := point{}
	clientToScreen(view.List, &origin)
	for _, a := range actors {
		p, ok := view.itemPos(a.src.Index)
		if !ok {
			continue
		}
		a.target = p
		a.endX = float64(origin.X + p.X)
		a.endY = float64(origin.Y + p.Y)
		logf("锁定 %q -> (%d,%d)", a.src.Name, p.X, p.Y)
	}
}

// parkAt stops short of the icon so the mouth reaches it and the body stays on screen.
func (s *show) parkAt(iconX, iconY float64) (float64, float64) {
	dx := iconX - s.pacX
	dy := iconY - s.pacY
	dist := math.Hypot(dx, dy)
	reach := s.pacR * 0.55
	cx, cy := iconX, iconY
	if dist > 1 {
		cx = iconX - dx/dist*reach
		cy = iconY - dy/dist*reach
	}
	m := s.pacR + 10
	minX := float64(s.ov.OriginX) + m
	maxX := float64(s.ov.OriginX+s.ov.W) - m
	minY := float64(s.ov.OriginY) + m
	maxY := float64(s.ov.OriginY+s.ov.H) - m
	if wb := workArea(); float64(wb.Bottom)-m < maxY {
		maxY = float64(wb.Bottom) - m
	}
	return clamp(cx, minX, maxX), clamp(cy, minY, maxY)
}

func (s *show) active() *actor {
	if s.step < 0 || s.step >= len(s.order) {
		return nil
	}
	return s.actors[s.order[s.step]]
}

func (s *show) beginLeg() {
	a := s.active()
	if a == nil {
		s.state = sCharge
		s.t = 0
		return
	}
	s.state = sTravel
	s.t = 0
	s.fromX, s.fromY = s.pacX, s.pacY
	iconX := a.homeX + s.glyph/2
	iconY := a.homeY + s.glyph/2
	s.toX, s.toY = s.parkAt(iconX, iconY)
	dist := hypot(s.toX-s.fromX, s.toY-s.fromY)
	s.leg = clamp(dist/720, 0.34, 0.78)
	s.pacDir = math.Atan2(iconY-s.fromY, iconX-s.fromX)
	a.gx, a.gy = a.homeX, a.homeY
	a.scale = 1
	a.eaten = false
	a.rot = 0
}

func (s *show) loop() {
	prev := time.Now()
	s.escArmed = !escDown()
	for !s.done && !s.cancel {
		if !s.ov.pump() {
			s.cancel = true
			break
		}
		if !escDown() {
			s.escArmed = true
		} else if s.escArmed {
			logf("用户按下 Esc")
			s.cancel = true
			break
		}
		now := time.Now()
		dt := now.Sub(prev).Seconds()
		prev = now
		if dt < 0 {
			dt = 0
		}
		if dt > 0.05 {
			dt = 0.05
		}
		s.update(dt)
		s.draw()
		if remain := 16*time.Millisecond - time.Since(now); remain > 0 {
			time.Sleep(remain)
		}
	}
}

func (s *show) update(dt float64) {
	s.t += dt
	s.chomp += dt * 9.5
	s.mouth = 12 + 52*math.Abs(math.Sin(s.chomp))
	s.stepParts(dt)
	switch s.state {
	case sTravel:
		u := clamp(s.t/s.leg, 0, 1)
		e := smooth(u)
		s.pacX = lerp(s.fromX, s.toX, e)
		s.pacY = lerp(s.fromY, s.toY, e)
		if a := s.active(); a != nil {
			s.pacDir = math.Atan2((a.homeY+s.glyph/2)-s.pacY, (a.homeX+s.glyph/2)-s.pacX)
		}
		if a := s.active(); a != nil && u > 0.64 {
			k := (u - 0.64) / 0.36
			k = k * k
			a.scale = 1 - 0.55*k
			cx := lerp(a.homeX+s.glyph/2, s.pacX, k)
			cy := lerp(a.homeY+s.glyph/2, s.pacY, k)
			a.gx = cx - s.glyph/2
			a.gy = cy - s.glyph/2
		}
		if u > 0.72 {
			s.mouth += (u - 0.72) / 0.28 * 26
		}
		if u >= 1 {
			s.state = sSwallow
			s.t = 0
			playWaka()
		}
	case sSwallow:
		u := clamp(s.t/0.24, 0, 1)
		s.mouth = 16 + 62*math.Sin(clamp(u, 0, 1)*math.Pi)
		if a := s.active(); a != nil {
			a.scale = (1 - u) * 0.45
			a.gx = s.pacX - s.glyph/2
			a.gy = s.pacY - s.glyph/2
		}
		if u >= 1 {
			if a := s.active(); a != nil {
				a.eaten = true
				a.scale = 0
				s.crumbs(s.pacX, s.pacY, 12)
			}
			s.step++
			if s.step >= len(s.order) {
				s.state = sCharge
				s.t = 0
			} else {
				s.beginLeg()
			}
		}
	case sCharge:
		if s.t >= 0.64 {
			s.explode()
			s.state = sScatter
			s.t = 0
		}
	case sScatter:
		dur := 1.08
		for _, a := range s.actors {
			uu := clamp(s.t/dur, 0, 1)
			e := 1 - math.Pow(1-uu, 3)
			cx := lerp(s.pacX, a.endX+s.glyph/2, e)
			cy := lerp(s.pacY, a.endY+s.glyph/2, e)
			// A little arc so they feel thrown, not slid.
			arc := math.Sin(uu*math.Pi) * 36
			a.gx = cx - s.glyph/2
			a.gy = cy - s.glyph/2 - arc
			a.scale = 0.12 + 0.88*e
			a.rot = a.spin * (1 - e)
			a.eaten = false
		}
		s.flash = math.Max(0, s.flash-dt*2.4)
		s.wave += dt * 1.35
		if s.t >= dur+0.02 {
			for _, a := range s.actors {
				a.gx, a.gy = a.endX, a.endY
				a.scale = 1
				a.rot = 0
			}
			s.state = sHold
			s.t = 0
		}
	case sHold:
		s.flash = math.Max(0, s.flash-dt*2.4)
		s.wave += dt
		if s.t >= 0.45 {
			s.done = true
		}
	}
}

func (s *show) explode() {
	playBoom()
	s.flash = 1
	s.wave = 0.02
	for i := 0; i < 180; i++ {
		ang := s.rng.Float64() * math.Pi * 2
		spd := 140 + s.rng.Float64()*980
		life := 0.40 + s.rng.Float64()*0.62
		s.parts = append(s.parts, particle{
			x: s.pacX, y: s.pacY,
			vx:   math.Cos(ang) * spd,
			vy:   math.Sin(ang)*spd - 120,
			life: life, max: life,
			sz:     4 + s.rng.Float64()*11,
			square: s.rng.Float64() < 0.4,
			color:  []uint32{0xFFFFD000, 0xFFFFF4B0, 0xFFFF7A18, 0xFFFFFFFF, 0xFFFF3A2F}[s.rng.Intn(5)],
		})
	}
	for _, a := range s.actors {
		a.spin = (s.rng.Float64() - 0.5) * 2.4
		a.gx = s.pacX - s.glyph/2
		a.gy = s.pacY - s.glyph/2
		a.scale = 0.12
		a.eaten = false
	}
}

func (s *show) crumbs(x, y float64, n int) {
	for i := 0; i < n; i++ {
		ang := s.rng.Float64() * math.Pi * 2
		spd := 40 + s.rng.Float64()*220
		life := 0.18 + s.rng.Float64()*0.22
		s.parts = append(s.parts, particle{
			x: x, y: y,
			vx:   math.Cos(ang) * spd,
			vy:   math.Sin(ang) * spd,
			life: life, max: life,
			sz:    3 + s.rng.Float64()*4,
			color: 0xFFFFD000,
		})
	}
}

func (s *show) stepParts(dt float64) {
	if len(s.parts) == 0 {
		return
	}
	dst := s.parts[:0]
	for _, p := range s.parts {
		p.life -= dt
		if p.life <= 0 {
			continue
		}
		p.x += p.vx * dt
		p.y += p.vy * dt
		p.vy += 460 * dt
		dst = append(dst, p)
	}
	s.parts = dst
}

func (s *show) draw() {
	o := s.ov
	o.begin()
	active := -1
	if (s.state == sTravel || s.state == sSwallow) && s.step < len(s.order) {
		active = s.order[s.step]
	}
	for i, a := range s.actors {
		if i == active || a.eaten || a.scale < 0.04 {
			continue
		}
		s.paintActor(a)
	}
	if active >= 0 {
		a := s.actors[active]
		if !a.eaten && a.scale >= 0.04 {
			ox, oy := a.gx, a.gy
			if s.state == sTravel {
				u := s.t / s.leg
				if u > 0.18 && u < 0.64 {
					a.gx += math.Sin(s.chomp*15) * 2.6
					a.gy += math.Cos(s.chomp*12) * 1.3
				}
			}
			s.paintActor(a)
			a.gx, a.gy = ox, oy
		}
	}
	if s.state == sTravel || s.state == sSwallow || s.state == sCharge {
		shakeX, shakeY := 0.0, 0.0
		scale := 1.0
		mouth := s.mouth
		if s.state == sCharge {
			u := clamp(s.t/0.64, 0, 1)
			shakeX = math.Sin(s.t*54) * 8 * u
			shakeY = math.Cos(s.t*46) * 5 * u
			scale = 1 + 0.28*u
			mouth = 18 + 64*u
		}
		r := s.pacR * scale
		m := r + 6
		dx := clamp(s.pacX+shakeX, float64(o.OriginX)+m, float64(o.OriginX+o.W)-m)
		dy := clamp(s.pacY+shakeY, float64(o.OriginY)+m, float64(o.OriginY+o.H)-m)
		if wb := workArea(); float64(wb.Bottom)-m < dy {
			dy = float64(wb.Bottom) - m
		}
		o.drawPac(dx, dy, r, s.pacDir, mouth)
	}
	o.flush()
	for i, a := range s.actors {
		if i == active || a.eaten || a.scale < 0.86 {
			continue
		}
		o.drawLabel(a.src.Name, a.gx+a.labelDX, a.gy+a.labelDY, a.labelW, math.Max(a.labelH, 28))
	}
	if s.state == sTravel && s.step == 0 && s.t < 1.6 {
		o.drawLabel("按 Esc 还原", float64(o.OriginX+o.W)-210, float64(o.OriginY)+12, 190, 32)
	}
	s.paintBurst()
	o.present()
	if s.state == sTravel && s.step == 0 && s.t > 0.15 {
		s.maybeShot("chase")
	}
	if s.state == sSwallow && s.step == 0 {
		s.maybeShot("bite")
	}
	if s.state == sScatter && s.t > 0.08 && s.t < 0.2 {
		s.maybeShot("boom")
	}
	if s.state == sCharge && s.t > 0.45 {
		s.maybeShot("charge")
	}
	if s.state == sHold && s.t > 0.2 {
		s.maybeShot("landed")
	}
}

func (s *show) paintActor(a *actor) {
	cx := a.gx + s.glyph/2
	cy := a.gy + s.glyph/2
	s.ov.drawIcon(a.src.Image, cx, cy, s.glyph, a.scale, a.rot)
}

func (s *show) paintBurst() {
	o := s.ov
	if s.flash > 0.02 {
		a := byte(clamp(s.flash, 0, 1) * 170)
		o.softDisc(s.pacX, s.pacY, 36+(1-s.flash)*120, 255, 220, 60, a)
	}
	if s.wave > 0 && s.wave < 1.15 {
		rad := 30 + s.wave*s.wave*480
		fade := 1.05 - s.wave
		if fade < 0 {
			fade = 0
		}
		o.softRing(s.pacX, s.pacY, rad, 8, 255, 214, 40, byte(fade*210))
	}
	for _, p := range s.parts {
		if p.life <= 0 || p.max <= 0 {
			continue
		}
		k := p.life / p.max
		sz := p.sz * (0.25 + 0.75*k)
		cr := byte(p.color >> 16)
		cg := byte(p.color >> 8)
		cb := byte(p.color)
		if p.square {
			o.softBox(p.x, p.y, sz, cr, cg, cb, byte(40+200*k))
		} else {
			o.softDisc(p.x, p.y, sz/2, cr, cg, cb, byte(40+200*k))
		}
	}
}

func (s *show) maybeShot(name string) {
	if os.Getenv("DESKFIRE_SHOTS") == "" || s.shots[name] {
		return
	}
	s.shots[name] = true
	path := os.TempDir() + "\\desk-fire-" + name + ".png"
	if err := s.ov.savePNG(path); err != nil {
		logf("截图失败 %s: %v", name, err)
	} else {
		logf("截图 %s", path)
	}
}

func fallbackGlyph(name string) *iconImage {
	const n = 128
	px := make([]byte, n*n*4)
	h := 0
	for _, r := range name {
		h = h*33 + int(r)
	}
	cr := byte(90 + (h>>16)&120)
	cg := byte(90 + (h>>8)&120)
	cb := byte(90 + h&120)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx := float64(x) - 63.5
			dy := float64(y) - 63.5
			if dx*dx+dy*dy > 58*58 {
				continue
			}
			i := (y*n + x) * 4
			px[i], px[i+1], px[i+2], px[i+3] = cb, cg, cr, 255
		}
	}
	return &iconImage{Width: n, Height: n, Pixels: px}
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func smooth(t float64) float64 { return t * t * (3 - 2*t) }

func hypot(x, y float64) float64 { return math.Hypot(x, y) }
