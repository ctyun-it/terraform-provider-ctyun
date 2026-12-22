package ctebs

import (
	"context"
	"github.com/ctyun-it/terraform-provider-ctyun/internal/core/core"
	"net/http"
)

// EbsUpdateEbsLabelsApi
/* 支持批量绑定/解绑云硬盘的标签 */
type EbsUpdateEbsLabelsApi struct {
	template core.CtyunRequestTemplate
	client   *core.CtyunClient
}

func NewEbsUpdateEbsLabelsApi(client *core.CtyunClient) *EbsUpdateEbsLabelsApi {
	return &EbsUpdateEbsLabelsApi{
		client: client,
		template: core.CtyunRequestTemplate{
			EndpointName: EndpointName,
			Method:       http.MethodPost,
			UrlPath:      "/v4/ebs/update-labels",
			ContentType:  "application/json",
		},
	}
}

func (a *EbsUpdateEbsLabelsApi) Do(ctx context.Context, credential core.Credential, req *EbsUpdateEbsLabelsRequest) (*EbsUpdateEbsLabelsResponse, error) {
	builder := core.NewCtyunRequestBuilder(a.template)
	builder.WithCredential(credential)
	ctReq := builder.Build()
	_, err := ctReq.WriteJson(struct {
		*EbsUpdateEbsLabelsRequest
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
	var resp EbsUpdateEbsLabelsResponse
	err = response.Parse(&resp)
	if err != nil {
		return &resp, err
	}
	return &resp, nil
}

type EbsUpdateEbsLabelsRequest struct {
	RegionID string                             `json:"regionID"`         /*  资源池ID。  */
	DiskIDs  string                             `json:"diskIDs"`          /*  云硬盘ID，多块使用英文逗号分割。  */
	Action   string                             `json:"action"`           /*  操作类型，可选值：BIND（绑定）、UNBIND（解绑）  */
	Labels   []*EbsUpdateEbsLabelsLabelsRequest `json:"labels,omitempty"` /*  云硬盘标签列表。  */
}

type EbsUpdateEbsLabelsLabelsRequest struct {
	Key   string `json:"key"`   /*  标签的key值。  */
	Value string `json:"value"` /*  标签的value值。  */
}

type EbsUpdateEbsLabelsResponse struct {
	StatusCode  *int32                               `json:"statusCode"`  /*  返回状态码(800为成功，900为失败)。  */
	Message     *string                              `json:"message"`     /*  成功或失败时的描述，一般为英文描述。  */
	Description *string                              `json:"description"` /*  成功或失败时的描述，一般为中文描述。  */
	ReturnObj   *EbsUpdateEbsLabelsReturnObjResponse `json:"returnObj"`   /*  返回数据体。返回成功时为空对象。  */
	ErrorCode   *string                              `json:"errorCode"`   /*  该参数已弃用，不再返回有意义的数据。  */
	Error       *string                              `json:"error"`       /*  业务细分码，为product.module.code三段式大驼峰码，请参考错误码。  */
}

type EbsUpdateEbsLabelsReturnObjResponse struct{}
