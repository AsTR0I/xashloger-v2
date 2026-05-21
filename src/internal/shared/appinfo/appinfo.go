package appinfo

import appinfodata "github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/appinfo"

func GetVersion() string {
	return appinfodata.Version
}

func GetCommit() string {
	return appinfodata.Commit
}

func GetServiceName() string {
	return appinfodata.Service
}

func GetCommitDate() string {
	return appinfodata.CommitDate
}

func GetFullVersion() string {
	return GetServiceName() + "/" + GetVersion()
}
