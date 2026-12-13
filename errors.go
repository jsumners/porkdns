package porkdns

import "errors"

var ErrAuthRequired = errors.New("missing one or both of api key and secret api key")
var ErrHttpReqFailed = errors.New("failed to get data from Porkbun API")
var ErrParseResFailed = errors.New("failed to parse response from Porkbun API")
