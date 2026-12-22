package ctebs

import (
	"context"
	"github.com/ctyun-it/terraform-provider-ctyun/internal/core/core"
	"net/http"
)

// EbsGetAutoRenewEbsApi
/* 查询一块包周期付费类型（包年包月）的云硬盘自动续订配置信息。 */
type EbsGetAutoRenewEbsApi struct {
	template core.CtyunRequestTemplate
	client   *core.CtyunClient
}

func NewEbsGetAutoRenewEbsApi(client *core.CtyunClient) *EbsGetAutoRenewEbsApi {
	return &EbsGetAutoRenewEbsApi{
		client: client,
		template: core.CtyunRequestTemplate{
			EndpointName: EndpointName,
			Method:       http.MethodGet,
			UrlPath:      "/v4/ebs/query-auto-renew",
			ContentType:  "application/json",
		},
	}
}

func (a *EbsGetAutoRenewEbsApi) Do(ctx context.Context, credential core.Credential, req *EbsGetAutoRenewEbsRequest) (*EbsGetAutoRenewEbsResponse, error) {
	builder := core.NewCtyunRequestBuilder(a.template)
	builder.WithCredential(credential)
	ctReq := builder.Build()
	ctReq.AddParam("regionID", req.RegionID)
	ctReq.AddParam("diskID", req.DiskID)
	response, err := a.client.RequestToEndpoint(ctx, ctReq)
	if err != nil {
		return nil, err
	}
	var resp EbsGetAutoRenewEbsResponse
	err = response.Parse(&resp)
	if err != nil {
		return &resp, err
	}
	return &resp, nil
}

type EbsGetAutoRenewEbsRequest struct {
	RegionID string `json:"regionID"` /*  资源池ID。  */
	DiskID   string `json:"diskID"`   /*  云硬盘ID。  */
}

type EbsGetAutoRenewEbsResponse struct {
	StatusCode  *int32                               `json:"statusCode"`  /*  返回状态码(800为成功，900为失败)。  */
	Message     *string                              `json:"message"`     /*  成功或失败时的描述，一般为英文描述。  */
	Description *string                              `json:"description"` /*  成功或失败时的描述，一般为中文描述。  */
	ReturnObj   *EbsGetAutoRenewEbsReturnObjResponse `json:"returnObj"`   /*  返回结构体。  */
	Error       *string                              `json:"error"`       /*  业务细分码，为product.module.code三段式大驼峰码，请参考错误码。  */
}

type EbsGetAutoRenewEbsReturnObjResponse struct {
	DiskID              *string `json:"diskID"`              /*  云硬盘ID。  */
	AutoRenewStatus     *int32  `json:"autoRenewStatus"`     /*  是否自动续订，取值范围：<br />● 0： 不续费。<br />● 1：自动续费。  */
	AutoRenewCycleType  *string `json:"autoRenewCycleType"`  /*  自动续订周期类型，取值范围：<br />● month：按月。<br />● year：按年。  */
	AutoRenewCycleCount *int32  `json:"autoRenewCycleCount"` /*  订购时长。  */
}
