package fairphone_mini

import (
"android/soong/android"
"android/soong/cc"
"fmt"
)

func init() {
	// for DEBUG
	// fmt.Println("fairphone_mini init start")
	android.RegisterModuleType("fairphone_mini_defaults", miniDefaultsFactory)
}

func miniDefaultsFactory()(android.Module) {
	module := cc.DefaultsFactory()
	android.AddLoadHook(module, miniDefaults)
	return module
}

func miniDefaults(ctx android.LoadHookContext) {
	type props struct {
		Cflags []string
	}

	p := &props{}
	p.Cflags = globalDefaults(ctx)
	ctx.AppendProperties(p)
}


func globalDefaults(ctx android.BaseContext) ([]string) {
	var cppflags []string

	fmt.Println("TARGET_BUILD_MMITEST", ctx.AConfig().IsEnvTrue("TARGET_BUILD_MMITEST"))
	if ctx.AConfig().IsEnvTrue("TARGET_BUILD_MMITEST") {
		cppflags = append(cppflags, "-DTARGET_BUILD_MMITEST=true")
	}

	return cppflags
} 