package core

import "time"

// GrowthOf는 추세선의 연평균 상승률(전체, 최근 5년)이다.
func GrowthOf(points []TrendPoint) Growth { return growth(points) }

// BuyRentPreview는 매수 vs 전세를 계산만 한다. BuyRent와 달리 앱에 저장된 가정을 바꾸지 않는다.
// cash, years가 0이면 앱에 저장된 값(없으면 기본값)을 쓴다. 단위는 만원.
func (a *App) BuyRentPreview(sgg, aptSeq string, area, cash, years int) (BuyRentStart, BuyRentResult, error) {
	st, err := a.BuyRentStart(sgg, aptSeq, area)
	if err != nil {
		return BuyRentStart{}, BuyRentResult{}, err
	}
	if cash > 0 {
		st.Input.Cash = cash
	}
	if years > 0 {
		st.Input.Years = years
	}
	return st, buyRent(st.Input), nil
}

// Now는 분석 기준 시각(한국 시간)이다.
func Now() time.Time { return time.Now().In(kst) }
