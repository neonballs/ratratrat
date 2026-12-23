package main

import (
	"math/rand"

	rr "ratratrat"
)

// Aliases into the shared simulation package so the renderer code stays terse.
type Vec3 = rr.Vec3
type Actor = rr.Actor
type Game = rr.Game
type World = rr.World
type Box = rr.Box
type Orb = rr.Orb
type Flag = rr.Flag
type Beam = rr.Beam
type Particle = rr.Particle
type FeedMsg = rr.FeedMsg
type Event = rr.Event
type SmokeArea = rr.SmokeArea
type WeaponDef = rr.WeaponDef
type Snapshot = rr.Snapshot
type Input = rr.Input
type Config = rr.Config

const (
	PR           = rr.PR
	PH           = rr.PH
	SLIDE_HEIGHT = rr.SLIDE_HEIGHT
	SLIDE_RADIUS = rr.SLIDE_RADIUS

	MODE_DM     = rr.MODE_DM
	MODE_CTF    = rr.MODE_CTF
	MODE_WAVES  = rr.MODE_WAVES
	MODE_TDM    = rr.MODE_TDM
	MODE_DEFUSE = rr.MODE_DEFUSE

	DEF_FREEZE    = rr.DEF_FREEZE
	DEF_LIVE      = rr.DEF_LIVE
	DEF_OVER      = rr.DEF_OVER
	DEF_ATK       = rr.DEF_ATK
	DEF_DEF       = rr.DEF_DEF
	BOMB_CARRIED  = rr.BOMB_CARRIED
	BOMB_DROPPED  = rr.BOMB_DROPPED
	BOMB_PLANTED  = rr.BOMB_PLANTED
	BOMB_DEFUSED  = rr.BOMB_DEFUSED
	BOMB_EXPLODED = rr.BOMB_EXPLODED

	W_KNIFE          = rr.W_KNIFE
	W_RAIL           = rr.W_RAIL
	W_DBLBARREL      = rr.W_DBLBARREL
	W_ROCKET         = rr.W_ROCKET
	W_BOW            = rr.W_BOW
	W_AR             = rr.W_AR
	W_KNIVES         = rr.W_KNIVES
	W_STICKY         = rr.W_STICKY
	W_MOLOTOV        = rr.W_MOLOTOV
	W_SHOTGUN        = rr.W_SHOTGUN
	W_MGUN           = rr.W_MGUN
	NUMW             = rr.NUMW
	NUM_GREN         = rr.NUM_GREN
	GREN_FLASH_BLIND = rr.GREN_FLASH_BLIND
	GRENADE_MAX      = rr.GRENADE_MAX
	GRENADE_REGEN    = rr.GRENADE_REGEN
	RAIL_MAX_STREAK  = rr.RAIL_MAX_STREAK
)

var (
	Dist2           = rr.Dist2
	weapons         = rr.Weapons
	Classes         = rr.Classes
	StandardLoadout = rr.StandardLoadout
	GrenadeNames    = rr.GrenadeNames
	SunDir          = rr.SunDir
	V3              = rr.V3
)

func clamp(v, lo, hi float64) float64 { return rr.Clamp(v, lo, hi) }
func lerp(a, b, t float64) float64    { return rr.Lerp(a, b, t) }
func itoa(n int) string               { return rr.Itoa(n) }
func stepActor(a *Actor, w *World, wish Vec3, jump bool, dt float64) {
	rr.StepActor(a, w, wish, jump, dt)
}
func newGame(mode int, rng *rand.Rand) *Game { return rr.NewGame(mode, rng) }
