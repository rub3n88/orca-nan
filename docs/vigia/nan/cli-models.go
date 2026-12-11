// Package models is the member's model list as the tool writers take it
// (catalogue.go), and the few names this CLI decides for itself.
//
// Everything this CLI writes about a model - its name, window, answer budget,
// inputs, reasoning - comes from the platform's description of it. Nothing
// here is a figure: this file used to hold a hand-written table of them, and
// a table written by hand drifts from what is served. A figure the platform
// does not report is zero, which every writer reads as "unknown" and leaves
// out of the config rather than guess.
package models

import "strings"

// Kind is what the model is for, from the mode the platform reports. Only
// Chat models go into the tool configs: a coding agent has nothing to do with
// a reranker.
type Kind string

const (
	Chat      Kind = "chat"
	Embedding Kind = "embedding"
	Rerank    Kind = "rerank"
	TTS       Kind = "text to speech"
	STT       Kind = "speech to text"
	Image     Kind = "image"
	Video     Kind = "video"
	// Unknown is a model the platform reported no mode for.
	Unknown Kind = "unknown"
)

// Kinds lists every Kind this CLI names.
var Kinds = []Kind{Chat, Embedding, Rerank, TTS, STT, Image, Video, Unknown}

// KindOf is the Kind a reported mode names. A mode this version does not
// know is shown as the platform spells it, in words.
func KindOf(mode string) Kind {
	switch mode {
	case "":
		return Unknown
	case "chat":
		return Chat
	case "embedding":
		return Embedding
	case "rerank":
		return Rerank
	case "audio_speech":
		return TTS
	case "audio_transcription":
		return STT
	case "image_generation":
		return Image
	case "video_generation":
		return Video
	}
	return Kind(strings.ReplaceAll(mode, "_", " "))
}

type Model struct {
	ID   string
	Kind Kind
	// The platform's display name, or the id when it reports none.
	Name string
	// The context window, prompt and answer together, in tokens. 0 is unknown.
	Context int
	// The answer budget a client should plan one turn against. 0 is unknown.
	Output int
	// Input modalities: always text, then image and audio when reported.
	Inputs []string
	// Whether it reasons before answering. nil is unknown.
	Reasoning *bool
	// Whether it calls tools. nil is unknown.
	ToolCall *bool
}

const (
	InputText  = "text"
	InputImage = "image"
	InputAudio = "audio"
)

// Default is what a tool is left pointing at when it has no preference of its
// own: the model the quickstart on nan.builders starts everyone with.
const Default = "deepseek-v4-flash"

// Coding is for tools whose whole job is an editor or an agent in a repo.
const Coding = "glm5.3-flash"

func (m Model) Accepts(input string) bool {
	for _, i := range m.Inputs {
		if i == input {
			return true
		}
	}
	return false
}

// Reasons is true only when the platform said the model reasons.
func (m Model) Reasons() bool { return m.Reasoning != nil && *m.Reasoning }
