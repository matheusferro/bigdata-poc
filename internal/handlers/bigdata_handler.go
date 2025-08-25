package handlers

import (
	"context"
	"fmt"

	//"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

const chQuery = `
SELECT * FROM default.taxi_zone_dictionary LIMIT 100;
`

type BigDataHandler struct {
	clickHouseClient IClickHouseClient
}

func NewBigDataHandler() BigDataHandler {
	ch, err := getClickHouseClient()
	if err != nil {
		panic("error initializing client")
	}
	return BigDataHandler{
		clickHouseClient: ch,
	}
}

func (h BigDataHandler) Handle(c context.Context, ctx *app.RequestContext) {
	hlog.Info("request handled")
	rows, err := h.clickHouseClient.RunSelect(c, chQuery)
	if err != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.H{"erro": "server errror"})
	}
	ctx.JSON(consts.StatusOK, utils.H{"data": rows})
}

type IClickHouseClient interface {
	RunSelect(context.Context, string) ([]TestDic, error)
}

type ClickHouseClient struct {
	clickHouse driver.Conn
}

type TestDic struct {
	LocationID  uint64 `json:"location_id"`
	Borough     string `json:"borought"`
	Zone        string `json:"zone"`
	ServiceZone string `json:"service_zone"`
}

func (ch ClickHouseClient) RunSelect(c context.Context, query string) ([]TestDic, error) {
	rows, err := ch.clickHouse.Query(c, query)
	if err != nil {
		hlog.Error("Error whiling select data", err)
		return nil, err
	}
	var result []TestDic
	for rows.Next() {
		var locID uint64
		var br, z, sz string
		if err := rows.Scan(&locID, &br, &z, &sz); err != nil {
			hlog.Error("Error scanning data", err)
			return nil, err
		}
		result = append(result, TestDic{LocationID: locID, Borough: br, Zone: z, ServiceZone: sz})
	}
	return result, nil
}

func getClickHouseClient() (IClickHouseClient, error) {
	var (
		ctx       = context.Background()
		conn, err = clickhouse.Open(&clickhouse.Options{
			Addr: []string{"localhost:9000"},
			Auth: clickhouse.Auth{
				Database: "default",
				Username: "adm",
				Password: "123456",
			},
			ClientInfo: clickhouse.ClientInfo{
				Products: []struct {
					Name    string
					Version string
				}{
					{Name: "an-example-go-client", Version: "0.1"},
				},
			},
			Debugf: func(format string, v ...interface{}) {
				fmt.Printf(format, v)
			},
		})
	)

	if err != nil {
		hlog.Error("error initializing connection", err)
		return nil, err
	}

	if err := conn.Ping(ctx); err != nil {
		hlog.Error("error initializing connection", err)
		if exception, ok := err.(*clickhouse.Exception); ok {
			fmt.Printf("Exception [%d] %s \n%s\n", exception.Code, exception.Message, exception.StackTrace)
		}
		return nil, err
	}
	return ClickHouseClient{clickHouse: conn}, nil
}
