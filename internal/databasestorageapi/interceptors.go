package databasestorageapi

import (
	"context"
	"net/http"
	"time"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/supportingfunctions"
	"github.com/elastic/elastic-transport-go/v8/elastictransport"
)

const backoffKeyType = "esclient_backoff" // ключ для context.Value
var zeroTime time.Time

func backoffInterceptor(metrics *esMetrics) elastictransport.InterceptorFunc {
	return func(next elastictransport.RoundTripFunc) elastictransport.RoundTripFunc {
		return func(req *http.Request) (*http.Response, error) {
			now := time.Now()

			// получаем состояние из контекста
			state, ok := req.Context().Value(backoffKeyType).(*backoffState)
			if !ok {
				state = &backoffState{}
			}

			var backoffThisAttempt time.Duration
			if state.lastEnd != zeroTime {
				backoffThisAttempt = now.Sub(state.lastEnd)
				state.total += backoffThisAttempt
			}

			// сетевой вызов
			resp, err := next(req)

			// обновляем lastEnd
			state.lastEnd = time.Now()
			req = req.WithContext(context.WithValue(req.Context(), backoffKeyType, state))

			// если это не первая попытка — фиксируем backoff
			if backoffThisAttempt > 0 {
				path := supportingfunctions.NormalizePath(req.URL.Path)
				metrics.backoff.WithLabelValues(req.Method, path).Observe(backoffThisAttempt.Seconds())
			}

			return resp, err
		}
	}
}
