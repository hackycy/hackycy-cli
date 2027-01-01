package server

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/hackycy/hackycy-cli/internal/terminal"
)

func runServer(opts *Options) error {
	if opts.Context.Err() != nil {
		return nil
	}
	op, err := start(opts)
	if err != nil {
		return err
	}
	defer op.Close()
	if opts.Context.Err() != nil {
		return op.Close()
	}
	run := opts.Terminal.Open(opts.Context)
	defer run.Close()
	if err := run.ResultCheckpoint("proxy-startup", op.startup.document()); err != nil {
		return errors.Join(err, op.Close())
	}
	opts.Logger.Info("Proxy server started", map[string]any{"bind": op.startup.bind, "agent": op.startup.agent})
	if err := op.Wait(opts.Context); err != nil {
		return err
	}
	opts.Logger.Info("Proxy server stopped", nil)
	return run.ResultCheckpoint("proxy-stopped", terminal.PresentationDocument{Blocks: []terminal.PresentationBlock{
		{Role: terminal.VisualRoleSuccess, Text: "Proxy server stopped."},
	}})
}

type startup struct {
	bind, console, agent string
}

func (s startup) document() terminal.PresentationDocument {
	return terminal.PresentationDocument{Blocks: []terminal.PresentationBlock{
		{Role: terminal.VisualRoleActive, Text: "Proxy server"},
		{Role: terminal.VisualRoleMuted, Text: "Bind: " + s.bind},
		{Role: terminal.VisualRoleActive, Text: "Console: " + s.console},
		{Role: terminal.VisualRoleMuted, Text: "Agent: " + s.agent},
	}}
}

type operation struct {
	lock      *os.File
	startup   startup
	servers   []*http.Server
	done      chan error
	closeOnce sync.Once
	closeErr  error
}

func start(opts *Options) (*operation, error) {
	in := opts.Input
	lock, err := lockState(in.StateDir)
	if err != nil {
		return nil, err
	}
	op := &operation{lock: lock, done: make(chan error, 2)}
	if err := op.listen(in, opts.Now()); err != nil {
		return nil, errors.Join(err, op.Close())
	}
	return op, nil
}

func (op *operation) listen(in Input, now time.Time) error {
	if !prepareDirectory(in.InstanceDir) {
		return errors.New("proxy instance directory must be private and writable")
	}
	config, host, err := managementTLS(in, now)
	if err != nil {
		return err
	}
	var agentConfig *tls.Config
	if in.AgentListen != "" {
		agentConfig, err = agentTLS(in, now)
		if err != nil {
			return err
		}
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(in.Address, strconv.Itoa(in.Port)))
	if err != nil {
		return errors.New("could not listen on the management address")
	}
	bind := listener.Addr().String()
	port := listener.Addr().(*net.TCPAddr).Port
	scheme := "http"
	if config != nil {
		listener = tls.NewListener(listener, config)
		scheme = "https"
	}
	op.startup = startup{bind: bind, console: scheme + "://" + net.JoinHostPort(host, strconv.Itoa(port)) + "/", agent: "disabled"}
	if agentConfig != nil {
		agent, err := net.Listen("tcp", in.AgentListen)
		if err != nil {
			listener.Close()
			return errors.New("could not bind the Agent listener")
		}
		op.startup.agent = "mTLS " + agent.Addr().String()
		op.serve(tls.NewListener(agent, agentConfig), http.NotFoundHandler())
	}
	op.serve(listener, managementHandler())
	return nil
}

func (op *operation) serve(listener net.Listener, handler http.Handler) {
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		// Raw handshake diagnostics can include peer-controlled certificate data.
		ErrorLog: log.New(io.Discard, "", 0),
	}
	op.servers = append(op.servers, server)
	go func() {
		err := server.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		} else if err != nil {
			err = errors.New("proxy listener stopped unexpectedly")
		}
		op.done <- err
	}()
}

func (op *operation) Wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return op.Close()
	case err := <-op.done:
		op.done <- err
		return op.Close()
	}
}

func (op *operation) Close() error {
	op.closeOnce.Do(func() {
		for _, server := range op.servers {
			op.closeErr = errors.Join(op.closeErr, server.Close())
		}
		for range op.servers {
			op.closeErr = errors.Join(op.closeErr, <-op.done)
		}
		if op.lock.Close() != nil {
			op.closeErr = errors.Join(op.closeErr, errors.New("could not close proxy state lock"))
		}
	})
	return op.closeErr
}
