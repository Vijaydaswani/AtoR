package cli

import (
	"bufio"
	"fmt"
	"strings"

	"ator/internal/conversation"
	"ator/internal/engine"
	"ator/internal/inference"
	"github.com/spf13/cobra"
)

func engineCommand(home *string) *cobra.Command {
	root := &cobra.Command{Use: "engine", Short: "Manage AToR's local inference backend"}
	root.AddCommand(&cobra.Command{Use: "install", Short: "Install a pinned, checksum-verified llama.cpp backend", Args: exact(0), RunE: func(c *cobra.Command, a []string) error {
		p, err := inference.Install(c.Context(), *home)
		if err != nil {
			return err
		}
		return output(c, map[string]string{"backend": "llama.cpp", "version": inference.BackendVersion, "path": p})
	}})
	return root
}
func chatCommand(home *string) *cobra.Command {
	var path, prompt string
	c := &cobra.Command{Use: "chat", Short: "Chat with a downloaded GGUF model on your CPU", Args: exact(0), RunE: func(c *cobra.Command, a []string) error {
		m := inference.New(c.Context(), *home)
		defer m.Stop()
		printBanner(c.ErrOrStderr())
		fmt.Fprintln(c.ErrOrStderr(), "Loading local model…")
		if err := m.Start(c.Context(), path, false); err != nil {
			return err
		}
		p, err := m.Provider()
		if err != nil {
			return err
		}
		s := conversation.New("terminal", "Model chat", p, nil, nil, engine.Options{})
		if prompt != "" {
			e, err := s.Send(c.Context(), prompt)
			if err != nil {
				return err
			}
			fmt.Fprintln(c.OutOrStdout(), e.Content)
			if e.Truncated {
				fmt.Fprintln(c.ErrOrStderr(), "Response reached the 256-token limit.")
			}
			return nil
		}
		return interact(c, s, "")
	}}
	c.Flags().StringVar(&path, "model-file", "", "GGUF file from ator model pull")
	c.Flags().StringVar(&prompt, "prompt", "", "Send one prompt and exit (omit for interactive chat)")
	return c
}
func interact(c *cobra.Command, s *conversation.Session, initial string) error {
	fmt.Fprintln(c.ErrOrStderr(), "AToR session · /exit to close · conversation stays in memory")
	send := func(text string) {
		e, err := s.Send(c.Context(), text)
		if err != nil {
			fmt.Fprintln(c.ErrOrStderr(), "Error:", err)
			return
		}
		fmt.Fprintln(c.OutOrStdout(), e.Content)
		if e.Truncated {
			fmt.Fprintln(c.ErrOrStderr(), "Response reached the 256-token limit.")
		}
	}
	if initial != "" {
		send(initial)
	}
	type input struct {
		line string
		err  error
		done bool
	}
	lines := make(chan input)
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		sc := bufio.NewScanner(c.InOrStdin())
		sc.Buffer(make([]byte, 4096), 8001)
		for sc.Scan() {
			select {
			case lines <- input{line: sc.Text()}:
			case <-stop:
				return
			}
		}
		select {
		case lines <- input{err: sc.Err(), done: true}:
		case <-stop:
		}
	}()
	for {
		fmt.Fprint(c.ErrOrStderr(), "\nyou> ")
		select {
		case <-c.Context().Done():
			return c.Context().Err()
		case in := <-lines:
			if in.done {
				return in.err
			}
			text := strings.TrimSpace(in.line)
			if text == "/exit" || text == "/quit" {
				return nil
			}
			if text != "" {
				send(text)
			}
		}
	}
}
