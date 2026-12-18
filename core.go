package main

import "math"

// ARA 2008 Robot Arm Safety Planner — core model. Plans collaborative robot arm zones: stopping distance, safety bubble radius, payload energy and the maximum safe speed for your separation.
// The bubble grows with reach plus stopping distance plus a 0.2 m body allowance.

const Agent = "ara2008"
const Port = 20080
const Version = "1.0.0"

type Field struct { Key string; Def, Lo, Hi float64; Unit string }
type Metric struct { Key, Label, Unit string; Dec int; Value float64 }

var Fields = []Field{{"reach_m", 1.2, 0.3, 3.5, "m"},
{"speed_ms", 0.8, 0.05, 3.0, "m/s"},
{"payload_kg", 5.0, 0.1, 50.0, "kg"},
{"reaction_s", 0.25, 0.05, 1.5, "s"},
{"brake_ms2", 4.0, 0.5, 12.0, "m/s²"},
{"separation_m", 1.9, 0.3, 6.0, "m"}}

func mn(a, b float64) float64 { return math.Min(a, b) }
func mx(a, b float64) float64 { return math.Max(a, b) }
func sq(x float64) float64 { return math.Sqrt(x) }
func tn(x float64) float64 { return math.Tan(x) }
func cl(x, a, b float64) float64 { return math.Max(a, math.Min(b, x)) }
func ab(x float64) float64 { return math.Abs(x) }

// Normalize fills defaults and clamps every field to its safe range.
func Normalize(in map[string]float64) map[string]float64 {
	out := map[string]float64{}
	for _, f := range Fields {
		v, ok := in[f.Key]
		if !ok || math.IsNaN(v) || math.IsInf(v, 0) { v = f.Def }
		out[f.Key] = cl(v, f.Lo, f.Hi)
	}
	return out
}

func DemoInput() map[string]float64 { return Normalize(nil) }

// Compute evaluates the domain model. Halving speed quarters payload energy: speed is the cheapest safety lever.
func Compute(raw map[string]float64) []Metric {
	in := Normalize(raw)
	reach_m := in["reach_m"]; _ = reach_m
	speed_ms := in["speed_ms"]; _ = speed_ms
	payload_kg := in["payload_kg"]; _ = payload_kg
	reaction_s := in["reaction_s"]; _ = reaction_s
	brake_ms2 := in["brake_ms2"]; _ = brake_ms2
	separation_m := in["separation_m"]; _ = separation_m
	_ = in
	return []Metric{{"stopping_m", "Stopping distance", "m", 3, speed_ms*reaction_s+speed_ms*speed_ms/(2.0*brake_ms2)},
{"bubble_m", "Safety bubble radius", "m", 2, reach_m+speed_ms*reaction_s+speed_ms*speed_ms/(2.0*brake_ms2)+0.2},
{"energy_j", "Payload kinetic energy", "J", 2, 0.5*payload_kg*speed_ms*speed_ms},
{"safe_speed_ms", "Max safe speed", "m/s", 2, mx(0.0,0.0-brake_ms2*reaction_s+sq(brake_ms2*reaction_s*brake_ms2*reaction_s+2.0*brake_ms2*mx(0.0,separation_m-reach_m-0.2)))},
{"score", "Safety score", "/100", 1, cl(55.0+(separation_m-(reach_m+speed_ms*reaction_s+speed_ms*speed_ms/(2.0*brake_ms2)+0.2))*45.0-0.5*payload_kg*speed_ms*speed_ms*0.8,0.0,100.0)}}
}

func Score(ms []Metric) float64 {
	for _, m := range ms { if m.Key == "score" { return m.Value } }
	return 0
}

func Verdict(score float64) string {
	if score >= 65 { return "good" }
	if score >= 40 { return "mid" }
	return "bad"
}
