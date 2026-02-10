package logger

import (
	"os"

	runtime "github.com/banzaicloud/logrus-runtime-formatter"
	"github.com/sirupsen/logrus"
)

func SetupLogger() {
	formatter := &runtime.Formatter{
		ChildFormatter: &logrus.TextFormatter{
			ForceColors:               true,
			ForceQuote:                true,
			EnvironmentOverrideColors: true,
			FullTimestamp:             true,
		},
		Line: true,
		File: true,
	}

	logrus.SetFormatter(formatter)

	logrus.AddHook(NewLogrusHook(logrus.AllLevels))
	logrus.SetOutput(os.Stdout)
}
