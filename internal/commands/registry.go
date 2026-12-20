package commands

import (
	"time"

	"github.com/bwmarrin/discordgo"
)

// HandlerFunc executes a Discord slash command interaction.
type HandlerFunc func(s *discordgo.Session, i *discordgo.InteractionCreate) error

// Command pairs an ApplicationCommand definition with its cooldown and handler.
type Command struct {
	Definition *discordgo.ApplicationCommand
	Cooldown   time.Duration
	Handler    HandlerFunc
}

// Registry stores all registered slash commands by name.
type Registry struct {
	order    []string
	commands map[string]Command
}

// NewRegistry creates an empty command registry.
func NewRegistry() *Registry {
	return &Registry{
		commands: make(map[string]Command),
	}
}

// Register adds one or more commands to the registry.
func (r *Registry) Register(cmds ...Command) {
	for _, cmd := range cmds {
		if cmd.Definition == nil || cmd.Definition.Name == "" {
			continue
		}
		name := cmd.Definition.Name
		if _, exists := r.commands[name]; !exists {
			r.order = append(r.order, name)
		}
		r.commands[name] = cmd
	}
}

// Get returns a registered command by name.
func (r *Registry) Get(name string) (Command, bool) {
	cmd, ok := r.commands[name]
	return cmd, ok
}

// Definitions returns all registered ApplicationCommand definitions in registration order.
func (r *Registry) Definitions() []*discordgo.ApplicationCommand {
	defs := make([]*discordgo.ApplicationCommand, 0, len(r.order))
	for _, name := range r.order {
		defs = append(defs, r.commands[name].Definition)
	}
	return defs
}
