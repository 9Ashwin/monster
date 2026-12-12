package sms

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ashwinyue/monster/pkg/log"
	genericoptions "github.com/ashwinyue/monster/pkg/options"
	kafkaconnector "github.com/ashwinyue/monster/pkg/queue"
)

// Server is a runnable background server.
type Server interface {
	RunOrDie()
	GracefulStop()
}

type HTTPServer struct {
	srv         *http.Server
	httpOptions *genericoptions.HTTPOptions
	tlsOptions  *genericoptions.TLSOptions
}

type MqServer struct {
	srv *kafkaconnector.KQueue
}

// NewHTTPServer builds the HTTP server, wiring TLS when configured.
func NewHTTPServer(
	httpOptions *genericoptions.HTTPOptions,
	tlsOptions *genericoptions.TLSOptions,
	g *gin.Engine,
) (*HTTPServer, error) {
	srv := &http.Server{Addr: httpOptions.Addr, Handler: g}

	if tlsOptions != nil && tlsOptions.UseTLS {
		tlsConfig, err := tlsOptions.TLSConfig()
		if err != nil {
			return nil, err
		}
		srv.TLSConfig = tlsConfig
	}

	return &HTTPServer{srv: srv, httpOptions: httpOptions, tlsOptions: tlsOptions}, nil
}

func (s *HTTPServer) RunOrDie() {
	log.Infof("Start to listening the incoming %s requests on %s", scheme(s.tlsOptions), s.httpOptions.Addr)

	var err error
	if s.tlsOptions != nil && s.tlsOptions.UseTLS {
		err = s.srv.ListenAndServeTLS("", "")
	} else {
		err = s.srv.ListenAndServe()
	}
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalw("Failed to start http(s) server", "err", err)
	}
}

func (s *HTTPServer) GracefulStop() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.srv.Shutdown(ctx); err != nil {
		log.Errorw(err, "Failed to gracefully shutdown http(s) server")
	}
}

// NewMqServer builds a Kafka consumer server around handler.
func NewMqServer(kafkaOptions *genericoptions.KafkaOptions, handler kafkaconnector.ConsumeHandler) (MqServer, error) {
	consumer, err := kafkaconnector.NewKQueue(kafkaOptions, handler)
	if err != nil {
		return MqServer{}, err
	}
	return MqServer{srv: consumer}, nil
}

func (s *MqServer) RunOrDie() {
	s.srv.Start()
}

func (s *MqServer) GracefulStop() {
	log.Infof("Gracefully stop mq server")
	s.srv.Stop()
}
