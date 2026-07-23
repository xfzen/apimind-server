package apimind

import (
	"apimind/api/internal/types"
	"apimind/internal/contract"
	"apimind/internal/domain"
)

func manualContractContext() contract.RequestContext {
	return contract.ManualRequestContext(0, "manual")
}

func manualChangeMeta(summary string) contract.ChangeMeta {
	return contract.ChangeMeta{
		Source:        contract.SourceManual,
		AgentProvider: "web_ui",
		ChangeReason:  "web_ui",
		ChangeSummary: summary,
	}
}

func contractErrResp(err error) *types.YapiResp {
	if err == nil {
		return nil
	}
	code := int64(400)
	msg := err.Error()
	if contract.IsPermissionDenied(err) {
		code = 403
	}
	return &types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}
}

func domainCategoryFromContract(group contract.Group) domain.InterfaceCategory {
	return domain.InterfaceCategory{
		ID:            group.ID,
		Name:          group.Name,
		ProjectID:     group.ProjectID,
		Desc:          group.Desc,
		Source:        group.Source,
		AgentProvider: group.AgentProvider,
		UpTime:        group.UpdatedAt,
	}
}

func domainInterfaceFromContract(detail contract.InterfaceDetail) domain.Interface {
	return domain.Interface{
		ID:                  detail.ID,
		Title:               detail.Title,
		Path:                detail.Path,
		Method:              detail.Method,
		ProjectID:           detail.ProjectID,
		CatID:               detail.GroupID,
		Status:              detail.Status,
		Source:              detail.Source,
		AgentProvider:       detail.AgentProvider,
		Desc:                detail.Desc,
		Markdown:            detail.Markdown,
		UpTime:              detail.UpdatedAt,
		ReqQuery:            detail.ReqQuery,
		ReqHeaders:          detail.ReqHeaders,
		ReqParams:           detail.ReqParams,
		ReqBodyType:         detail.ReqBodyType,
		ReqBodyIsJSONSchema: detail.ReqBodyIsJSONSchema,
		ReqBodyForm:         detail.ReqBodyForm,
		ReqBodyOther:        detail.ReqBodyOther,
		ResBodyType:         detail.ResBodyType,
		ResBody:             detail.ResBody,
		ResBodyIsJSONSchema: detail.ResBodyIsJSONSchema,
	}
}
