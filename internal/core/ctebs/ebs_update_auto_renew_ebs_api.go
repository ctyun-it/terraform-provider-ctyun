package ctebs

import (
	"context"
	"github.com/ctyun-it/terraform-provider-ctyun/internal/core/core"
	"net/http"
)

// EbsUpdateAutoRenewEbsApi
/* 对原包周期付费类型（包年包月）的云硬盘自动续订配置进行修改，包括开启自动续订或关闭自动续订。 */
type EbsUpdateAutoRenewEbsApi struct {
	template core.CtyunRequestTemplate
	client   *core.CtyunClient
}

func NewEbsUpdateAutoRenewEbsApi(client *core.CtyunClient) *EbsUpdateAutoRenewEbsApi {
	return &EbsUpdateAutoRenewEbsApi{
		client: client,
		template: core.CtyunRequestTemplate{
			EndpointName: EndpointName,
			Method:       http.MethodPost,
			UrlPath:      "/v4/ebs/update-auto-renew",
			ContentType:  "application/json",
		},
	}
}

func (a *EbsUpdateAutoRenewEbsApi) Do(ctx context.Context, credential core.Credential, req *EbsUpdateAutoRenewEbsRequest) (*EbsUpdateAutoRenewEbsResponse, error) {
	builder := core.NewCtyunRequestBuilder(a.template)
	builder.WithCredential(credential)
	ctReq := builder.Build()
	_, err := ctReq.WriteJson(struct {
		*EbsUpdateAutoRenewEbsRequest
	}{
		req,
	}, a.template.ContentType)
	if err != nil {
		return nil, err
	}
	response, err := a.client.RequestToEndpoint(ctx, ctReq)
	if err != nil {
		return nil, err
	}
	var resp EbsUpdateAutoRenewEbsResponse
	err = response.Parse(&resp)
	if err != nil {
		return &resp, err
	}
	return &resp, nil
}

type EbsUpdateAutoRenewEbsRequest struct {
	RegionID            string  `json:"regionID"`                      /*  资源池ID。  */
	DiskIDs             string  `json:"diskIDs"`                       /*  云硬盘ID列表，多个云硬盘使用英文逗号分割。  */
	AutoRenewStatus     int32   `json:"autoRenewStatus"`               /*  是否自动续订，取值范围：<br />● 0：不续费。<br />● 1：自动续费。<br />注：如填写值为1，而不填写autoRenewCycleType和autoRenewCycleCount，则默认开启自动续订且自动续订周期为1个月；如填写值为0，则autoRenewCycleType和autoRenewCycleCount填写无效。  */
	AutoRenewCycleType  *string `json:"autoRenewCycleType,omitempty"`  /*  自动续订周期类型，取值范围：<br />● month：按月。<br />● year：按年。<br />注：不填默认值（缺省值）为month。  */
	AutoRenewCycleCount *int32  `json:"autoRenewCycleCount,omitempty"` /*  订购时长，该参数需要与autoRenewCycleType一同使用<br />注：当autoRenewCycleType为month时，取值范围为[1, 11]；当autoRenewCycleType为year时，取值范围为[1, 3]。即按月最大可自动续订11个月，按年最大自动续订3年。  */
}

type EbsUpdateAutoRenewEbsResponse struct {
	StatusCode  *int32  `json:"statusCode"`  /*  返回状态码(800为成功，900为失败)。  */
	Message     *string `json:"message"`     /*  成功或失败时的描述，一般为英文描述。  */
	Description *string `json:"description"` /*  成功或失败时的描述，一般为中文描述。  */
	Error       *string `json:"error"`       /*  业务细分码，为product.module.code三段式大驼峰码，请参考错误码。  */
}
