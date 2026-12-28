package alipay_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/smartwalle/alipay/v3"
)

func TestClient_TradeAppPay(t *testing.T) {
	t.Log("========== TradeAppPay ==========")
	var p = alipay.TradeAppPay{}
	p.NotifyURL = "http://203.86.24.181:3000/alipay"
	p.Body = "body"
	p.Subject = "商品标题"
	p.OutTradeNo = "01010101"
	p.TotalAmount = "100.00"
	p.ProductCode = "p_1010101"
	param, err := client.TradeAppPay(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(param)
}

func TestClient_TradePagePay(t *testing.T) {
	t.Log("========== TradePagePay ==========")
	var p = alipay.TradePagePay{}
	p.NotifyURL = "http://220.112.233.229:3000/alipay"
	p.ReturnURL = "http://220.112.233.229:3000"
	p.Subject = "修正了中文的 Bug"
	p.OutTradeNo = "trade_no_201706230111212"
	p.TotalAmount = "10.00"
	p.ProductCode = "FAST_INSTANT_TRADE_PAY"

	p.GoodsDetail = []*alipay.GoodsDetail{&alipay.GoodsDetail{
		GoodsId:   "123",
		GoodsName: "xxx",
		Quantity:  1,
		Price:     13,
	}}

	url, err := client.TradePagePay(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(url)
}

func TestTradePagePayExtendParams(t *testing.T) {
	encode := func(params alipay.ExtendParams) map[string]string {
		t.Helper()
		var p alipay.TradePagePay
		p.ExtendParams = &params
		data, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		var request struct {
			ExtendParams map[string]string `json:"extend_params"`
		}
		if err := json.Unmarshal(data, &request); err != nil {
			t.Fatal(err)
		}
		return request.ExtendParams
	}

	const config = `{"paySolutionScene":"ENTERPRISE_PAY"}`
	params := encode(alipay.ExtendParams{PaySolution: "E_PAY", PaySolutionConfig: config})
	if params["paySolution"] != "E_PAY" || params["paySolutionConfig"] != config {
		t.Fatalf("unexpected B2B extend_params: %v", params)
	}

	params = encode(alipay.ExtendParams{SysServiceProviderId: "2088"})
	for _, key := range []string{"paySolution", "paySolutionConfig"} {
		if _, ok := params[key]; ok {
			t.Errorf("extend_params should omit unset %s", key)
		}
	}
}

func TestClient_TradePreCreate(t *testing.T) {
	t.Log("========== TradePreCreate ==========")
	var p = alipay.TradePreCreate{}
	p.OutTradeNo = "no_0001"
	p.Subject = "测试订单"
	p.TotalAmount = "10.10"

	rsp, err := client.TradePreCreate(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}

	if rsp.IsFailure() {
		t.Fatal(rsp.Msg, rsp.SubMsg)
	}
	t.Logf("%v", rsp)
}

func TestClient_TradePay(t *testing.T) {
	t.Log("========== Trade ==========")
	var p = alipay.TradePay{}
	p.OutTradeNo = "no_000111"
	p.Subject = "测试订单"
	p.TotalAmount = "10.10"
	p.Scene = "bar_code"
	p.AuthCode = "扫描用户的支付码"

	rsp, err := client.TradePay(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}

	if rsp.IsFailure() {
		t.Fatal(rsp.Msg, rsp.SubMsg)
	}
	t.Logf("%v", rsp)
}

func TestClient_TradeQuery(t *testing.T) {
	t.Log("========== TradeQuery ==========")
	var p = alipay.TradeQuery{}
	p.OutTradeNo = "trade_no_20170623021124"
	p.QueryOptions = []string{"TRADE_SETTLE_INFO"}

	rsp, err := client.TradeQuery(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}

	if rsp.IsFailure() {
		t.Fatal(rsp.Code, rsp.Msg, rsp.SubMsg)
	}
	t.Logf("%v", rsp)
}

func TestClient_TradeQuery2(t *testing.T) {
	t.Log("========== TradeQuery ==========")
	var p = alipay.NewPayload("alipay.trade.query")
	p.AddBizField("out_trade_no", "trade_no_20170623021124")
	p.AddBizField("query_options", []string{"TRADE_SETTLE_INFO"})

	var rsp *alipay.TradeQueryRsp
	var err = client.Request(context.Background(), p, &rsp)

	if err != nil {
		t.Fatal(err)
	}

	if rsp.IsFailure() {
		t.Fatal(rsp.Code, rsp.Msg, rsp.SubMsg)
	}
	t.Logf("%v", rsp)
}

func TestClient_TradeQuery3(t *testing.T) {
	t.Log("========== TradeQuery ==========")
	var p = alipay.NewPayload("alipay.trade.query")
	p.AddBizField("out_trade_no", "trade_no_20170623021124")
	p.AddBizField("query_options", []string{"TRADE_SETTLE_INFO"})

	var rsp map[string]interface{}
	var err = client.Request(context.Background(), p, &rsp)

	if err != nil {
		t.Fatal(err)
	}

	t.Logf("%v", rsp)
}

func TestClient_TradeRefund(t *testing.T) {
	t.Log("========== TradeRefund ==========")
	var p = alipay.TradeRefund{}
	p.RefundAmount = "100"
	p.OutTradeNo = "trade_no_20170623021124"
	p.OutRequestNo = "111"
	rsp, err := client.TradeRefund(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}

	if rsp.IsFailure() {
		t.Fatal(rsp.Msg, rsp.SubMsg)
	}
	t.Logf("%v", rsp)
}

func TestClient_TradeFastPayRefundQuery(t *testing.T) {
	t.Log("========== TradeFastPayRefundQuery ==========")
	var p = alipay.TradeFastPayRefundQuery{}
	p.OutTradeNo = "trade_no_20170623021124"
	p.OutRequestNo = "11"
	p.QueryOptions = []string{"refund_detail_item_list"}

	rsp, err := client.TradeFastPayRefundQuery(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}

	if rsp.IsFailure() {
		t.Fatal(rsp.Msg, rsp.SubMsg)
	}
	t.Logf("%v", rsp)
}

func TestClient_TradeRefundAsync(t *testing.T) {
	t.Log("========== TradeRefundAsync ==========")
	var p = alipay.TradeRefundAsync{}
	p.OutTradeNo = "20150320010101001"
	p.RefundAmount = "10.12"
	p.RefundReason = "测试退款"
	p.OutRequestNo = "20150320010101001uk"
	p.NotifyURL = "http://127.0.0.1:9090/notify/ali-refund"

	rsp, err := client.TradeRefundAsync(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}

	if rsp.IsFailure() {
		t.Fatal(rsp.Msg, rsp.SubMsg)
	}
	t.Logf("%v", rsp)
}

func TestClient_TradeMergePreCreate(t *testing.T) {
	t.Log("========== TradeMergePreCreate ==========")
	var p = alipay.TradeMergePreCreate{}

	rsp, err := client.TradeMergePreCreate(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}

	if rsp.IsFailure() {
		t.Fatal(rsp.Msg, rsp.SubMsg)
	}
	t.Logf("%v", rsp)
}
func TestClient_OpenMiniOrderCreate(t *testing.T) {
	t.Log("========== OpenMiniOrderCreate ==========")
	var p = alipay.OpenMiniOrderCreate{}

	rsp, err := client.OpenMiniOrderCreate(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}

	if rsp.IsFailure() {
		t.Fatal(rsp.Msg, rsp.SubMsg)
	}
	t.Logf("%v", rsp)
}
