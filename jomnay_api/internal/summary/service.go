package summary

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/jmoiron/sqlx"

	"jomnay-api/pkg/period"
	"jomnay-api/pkg/responses"
	"jomnay-api/pkg/share"
)

type SummaryService interface {
	Get(ctx context.Context, uCtx *share.UserContext, req *SummaryRequest) (*Summary, *responses.ErrorResponse)
}

type SummaryServiceImpl struct {
	Repo SummaryRepo
	loc  *time.Location
}

func NewSummaryServiceImpl(db *sqlx.DB) *SummaryServiceImpl {
	return &SummaryServiceImpl{Repo: NewSummaryRepoImpl(db), loc: period.Location()}
}

// Get returns the month's totals per currency and per category.
func (s *SummaryServiceImpl) Get(ctx context.Context, uCtx *share.UserContext, req *SummaryRequest) (*Summary, *responses.ErrorResponse) {
	from, to, err := period.MonthRange(req.Month, s.loc)
	if err != nil {
		return nil, responses.NewErrorResponse("invalid_request", err).WithStatus(http.StatusBadRequest)
	}

	rows, errRes := s.Repo.ByCategory(ctx, uCtx.UserID, from, to)
	if errRes != nil {
		return nil, errRes
	}

	return &Summary{
		Month:      from.Format("2006-01"),
		Totals:     totalsByCurrency(rows),
		ByCategory: rows,
	}, nil
}

// totalsByCurrency adds up the category rows into one total per currency, USD first.
func totalsByCurrency(rows []CategoryTotal) []CurrencyTotal {
	sums := map[string]*CurrencyTotal{}
	for _, r := range rows {
		t, ok := sums[r.Currency]
		if !ok {
			t = &CurrencyTotal{Currency: r.Currency}
			sums[r.Currency] = t
		}
		t.Amount += r.Amount
		t.Count += r.Count
	}

	out := make([]CurrencyTotal, 0, len(sums))
	for _, t := range sums {
		out = append(out, *t)
	}
	// map order is random, so sort for a stable response: "USD" > "KHR" puts USD first
	sort.Slice(out, func(i, j int) bool { return out[i].Currency > out[j].Currency })
	return out
}
