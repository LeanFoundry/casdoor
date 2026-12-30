// Copyright 2021 The Casdoor Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package controllers

import (
	"github.com/LeanFoundry/door/object"
	"github.com/LeanFoundry/door/util"
	"github.com/beego/beego/v2/core/utils/pagination"
)

// GetRecords
// @Title GetRecords
// @Tag Record API
// @Description get all records
// @Param   pageSize     query    string  true        "The size of each page"
// @Param   p     query    string  true        "The number of the page"
// @Success 200 {object} object.Record The Response object
// @router /get-records [get]
func (c *ApiController) GetRecords() {
	organization, ok := c.RequireAdmin()
	if !ok {
		return
	}

	field := c.Ctx.Input.Query("field")
	value := c.Ctx.Input.Query("value")
	sortField := c.Ctx.Input.Query("sortField")
	sortOrder := c.Ctx.Input.Query("sortOrder")
	organizationName := c.Ctx.Input.Query("organizationName")

	limit := getPageSize(c.Ctx.Input.Query("pageSize"), defaultPageSize)
	if c.IsGlobalAdmin() && organizationName != "" {
		organization = organizationName
	}
	filterRecord := &object.Record{Organization: organization}
	count, err := object.GetRecordCount(field, value, filterRecord)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	paginator := pagination.NewPaginator(c.Ctx.Request, limit, count)
	records, err := object.GetPaginationRecords(paginator.Offset(), limit, field, value, sortField, sortOrder, filterRecord)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	c.ResponseOk(records, paginator.Nums())
}

// GetRecordsByFilter
// @Tag Record API
// @Title GetRecordsByFilter
// @Description get records by filter
// @Param   filter  body string     true  "filter Record message"
// @Success 200 {object} object.Record The Response object
// @router /get-records-filter [post]
func (c *ApiController) GetRecordsByFilter() {
	organization, ok := c.RequireAdmin()
	if !ok {
		return
	}

	body := string(c.Ctx.Input.RequestBody)

	record := &object.Record{}
	err := util.JsonToStruct(body, record)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	if organization != "" {
		record.Owner, record.Organization = organization, organization
	}

	records, err := object.GetRecordsByField(record, maxPageSize)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	c.ResponseOk(records)
}
