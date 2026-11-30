package test

import (
	"github.com/buddy/api-go-sdk/buddy"
	"testing"
)

func testVariableCreate(client *buddy.Client, workspace *buddy.Workspace, project *buddy.Project, env *buddy.Environment, typ string, enc bool, set bool, out *buddy.Variable) func(t *testing.T) {
	return func(t *testing.T) {
		_, privateKey, err := GenerateRsaKeyPair()
		if err != nil {
			t.Fatal(ErrorFormatted("create rsa key pair", err))
		}
		key := RandString(10)
		val := RandString(10)
		desc := RandString(10)
		agentNote := RandString(10)
		fileChmod := ""
		filePath := ""
		filePlace := ""
		runOnlySet := set
		disabled := false
		pipelinesAccessLevel := buddy.VariableAccessLevelDenied
		sandboxesAccessLevel := buddy.VariableAccessLevelUseOnly
		ops := buddy.VariableOps{
			Key:             &key,
			Value:           &val,
			Type:            &typ,
			Note:            &desc,
			AgentNote:       &agentNote,
			Settable:        &set,
			RunOnlySettable: &runOnlySet,
			Encrypted:       &enc,
			Disabled:        &disabled,
		}
		if env == nil {
			ops.PipelinesAccessLevel = &pipelinesAccessLevel
			ops.SandboxesAccessLevel = &sandboxesAccessLevel
		}
		if typ == buddy.VariableTypeSshKey {
			val = privateKey
			fileChmod = "666"
			filePath = "~/.ssh/" + RandString(6)
			filePlace = buddy.VariableSshKeyFilePlaceContainer
			ops.FileChmod = &fileChmod
			ops.FilePlace = &filePlace
			ops.FilePath = &filePath
			ops.Value = &val
		}
		if project != nil {
			ops.Project = &buddy.VariableProject{
				Name: project.Name,
			}
		}
		if env != nil {
			ops.Environment = &buddy.VariableEnvironment{
				Id: env.Id,
			}
		}
		variable, _, err := client.VariableService.Create(workspace.Domain, &ops)
		if err != nil {
			t.Fatal(ErrorFormatted("VariableService.Create", err))
		}
		err = CheckVariable(variable, key, val, typ, desc, agentNote, set, enc, filePath, fileChmod, filePlace, 0, project, env, &ops)
		if err != nil {
			t.Fatal(err)
		}
		*out = *variable
	}
}

func testVariableUpdate(client *buddy.Client, workspace *buddy.Workspace, project *buddy.Project, env *buddy.Environment, out *buddy.Variable) func(t *testing.T) {
	return func(t *testing.T) {
		_, privateKey, err := GenerateRsaKeyPair()
		if err != nil {
			t.Fatal(ErrorFormatted("create rsa key pair", err))
		}
		val := RandString(10)
		desc := ""
		agentNote := RandString(10)
		set := false
		enc := true
		filePath := ""
		filePlace := ""
		fileChmod := ""
		runOnlySet := false
		disabled := true
		pipelinesAccessLevel := buddy.VariableAccessLevelUseOnly
		sandboxesAccessLevel := buddy.VariableAccessLevelDenied
		ops := buddy.VariableOps{
			Value:           &val,
			Note:            &desc,
			AgentNote:       &agentNote,
			Settable:        &set,
			RunOnlySettable: &runOnlySet,
			Encrypted:       &enc,
			Disabled:        &disabled,
		}
		if env == nil {
			ops.PipelinesAccessLevel = &pipelinesAccessLevel
			ops.SandboxesAccessLevel = &sandboxesAccessLevel
		}
		if out.Type == buddy.VariableTypeSshKey {
			val = privateKey
			filePath = "/bec/" + RandString(5)
			filePlace = buddy.VariableSshKeyFilePlaceNone
			fileChmod = "600"
			ops.FilePath = &filePath
			ops.FilePlace = &filePlace
			ops.FileChmod = &fileChmod
			ops.Value = &val
		}
		variable, _, err := client.VariableService.Update(workspace.Domain, out.Id, &ops)
		if err != nil {
			t.Fatal(ErrorFormatted("VariableService.Patch", err))
		}
		err = CheckVariable(variable, out.Key, val, out.Type, desc, agentNote, set, enc, filePath, fileChmod, filePlace, out.Id, project, env, &ops)
		if err != nil {
			t.Fatal(err)
		}
		*out = *variable
	}
}

func testVariableGet(client *buddy.Client, workspace *buddy.Workspace, project *buddy.Project, env *buddy.Environment, out *buddy.Variable) func(t *testing.T) {
	return func(t *testing.T) {
		variable, _, err := client.VariableService.Get(workspace.Domain, out.Id)
		if err != nil {
			t.Fatal(ErrorFormatted("VariableService.Get", err))
		}
		err = CheckVariable(variable, out.Key, out.Value, out.Type, out.Note, out.AgentNote, out.Settable, out.Encrypted, out.FilePath, out.FileChmod, out.FilePlace, out.Id, project, env, nil)
		if err != nil {
			t.Fatal(err)
		}
		*out = *variable
	}
}

func testVariableGetList(client *buddy.Client, workspace *buddy.Workspace, project *buddy.Project, env *buddy.Environment, count int) func(t *testing.T) {
	return func(t *testing.T) {
		query := buddy.VariableGetListQuery{}
		if project != nil {
			query.ProjectName = project.Name
		}
		if env != nil {
			query.EnvironmentId = env.Id
		}
		variables, _, err := client.VariableService.GetList(workspace.Domain, &query)
		if err != nil {
			t.Fatal(ErrorFormatted("VariableService.GetList", err))
		}
		err = CheckVariables(variables, count)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func testVariableDelete(client *buddy.Client, workspace *buddy.Workspace, out *buddy.Variable) func(t *testing.T) {
	return func(t *testing.T) {
		_, err := client.VariableService.Delete(workspace.Domain, out.Id)
		if err != nil {
			t.Fatal(ErrorFormatted("VariableService.Delete", err))
		}
	}
}

func TestVariableEnv(t *testing.T) {
	seed, err := SeedInitialData(&SeedOps{
		workspace: true,
	})
	if err != nil {
		t.Fatal(ErrorFormatted("SeedInitialData", err))
	}
	env, err := createTestEnvironment(seed.Client, seed.Workspace.Domain, "")
	if err != nil {
		t.Fatal(ErrorFormatted("EnvironmentService.Create", err))
	}
	var variable buddy.Variable
	t.Run("Create", testVariableCreate(seed.Client, seed.Workspace, nil, env, buddy.VariableTypeVar, false, true, &variable))
	t.Run("Update", testVariableUpdate(seed.Client, seed.Workspace, nil, env, &variable))
	t.Run("Get", testVariableGet(seed.Client, seed.Workspace, nil, env, &variable))
	t.Run("GetList", testVariableGetList(seed.Client, seed.Workspace, nil, nil, 1))
	t.Run("GetListInEnv", testVariableGetList(seed.Client, seed.Workspace, nil, env, 1))
	t.Run("Delete", testVariableDelete(seed.Client, seed.Workspace, &variable))
}

func TestVariable(t *testing.T) {
	seed, err := SeedInitialData(&SeedOps{
		workspace: true,
		project:   true,
	})
	if err != nil {
		t.Fatal(ErrorFormatted("SeedInitialData", err))
	}
	var variable buddy.Variable
	t.Run("Create", testVariableCreate(seed.Client, seed.Workspace, nil, nil, buddy.VariableTypeVar, false, true, &variable))
	t.Run("Update", testVariableUpdate(seed.Client, seed.Workspace, nil, nil, &variable))
	t.Run("Get", testVariableGet(seed.Client, seed.Workspace, nil, nil, &variable))
	t.Run("GetList", testVariableGetList(seed.Client, seed.Workspace, nil, nil, 2))
	t.Run("GetListInProject", testVariableGetList(seed.Client, seed.Workspace, seed.Project, nil, 1))
	t.Run("Delete", testVariableDelete(seed.Client, seed.Workspace, &variable))
}

func TestVariableSsh(t *testing.T) {
	seed, err := SeedInitialData(&SeedOps{
		workspace: true,
		project:   true,
	})
	if err != nil {
		t.Fatal(ErrorFormatted("SeedInitialData", err))
	}
	var variable buddy.Variable
	t.Run("Create", testVariableCreate(seed.Client, seed.Workspace, seed.Project, nil, buddy.VariableTypeSshKey, true, false, &variable))
	t.Run("Update", testVariableUpdate(seed.Client, seed.Workspace, seed.Project, nil, &variable))
	t.Run("Get", testVariableGet(seed.Client, seed.Workspace, seed.Project, nil, &variable))
	t.Run("GetList", testVariableGetList(seed.Client, seed.Workspace, nil, nil, 1))
	t.Run("GetListInProject", testVariableGetList(seed.Client, seed.Workspace, seed.Project, nil, 2))
	t.Run("Delete", testVariableDelete(seed.Client, seed.Workspace, &variable))
}

func testVariableAllowedRulesCreate(client *buddy.Client, workspace *buddy.Workspace, project *buddy.Project, pipeline *buddy.Pipeline, projectEnv *buddy.Environment, workspaceEnv *buddy.Environment, out *buddy.Variable) func(t *testing.T) {
	return func(t *testing.T) {
		key := RandString(10)
		val := RandString(10)
		pipelinesAccessLevel := buddy.VariableAccessLevelUseOnly
		sandboxesAccessLevel := buddy.VariableAccessLevelDenied
		allowedPipelines := []*buddy.VariableAllowedPipeline{{
			Project:     project.Name,
			Pipeline:    pipeline.Name,
			AccessLevel: buddy.VariableAccessLevelDenied,
		}}
		allowedEnvironments := []*buddy.VariableAllowedEnvironment{{
			Project:     project.Name,
			Environment: projectEnv.Identifier,
			AccessLevel: buddy.VariableAccessLevelUseOnly,
		}, {
			Environment: workspaceEnv.Identifier,
			AccessLevel: buddy.VariableAccessLevelUseOnly,
		}}
		ops := buddy.VariableOps{
			Key:                  &key,
			Value:                &val,
			PipelinesAccessLevel: &pipelinesAccessLevel,
			SandboxesAccessLevel: &sandboxesAccessLevel,
			AllowedPipelines:     &allowedPipelines,
			AllowedEnvironments:  &allowedEnvironments,
		}
		variable, _, err := client.VariableService.Create(workspace.Domain, &ops)
		if err != nil {
			t.Fatal(ErrorFormatted("VariableService.Create", err))
		}
		err = CheckVariableAllowedRules(variable, allowedPipelines, nil, allowedEnvironments)
		if err != nil {
			t.Fatal(err)
		}
		*out = *variable
	}
}

func testVariableAllowedRulesUpdate(client *buddy.Client, workspace *buddy.Workspace, project *buddy.Project, pipeline *buddy.Pipeline, workspaceEnv *buddy.Environment, out *buddy.Variable) func(t *testing.T) {
	return func(t *testing.T) {
		allowedPipelines := []*buddy.VariableAllowedPipeline{{
			Project:     project.Name,
			Pipeline:    pipeline.Name,
			Action:      RandString(10),
			AccessLevel: buddy.VariableAccessLevelDenied,
		}}
		allowedEnvironments := []*buddy.VariableAllowedEnvironment{{
			Environment: workspaceEnv.Identifier,
			AccessLevel: buddy.VariableAccessLevelUseOnly,
		}}
		ops := buddy.VariableOps{
			AllowedPipelines:    &allowedPipelines,
			AllowedEnvironments: &allowedEnvironments,
		}
		variable, _, err := client.VariableService.Update(workspace.Domain, out.Id, &ops)
		if err != nil {
			t.Fatal(ErrorFormatted("VariableService.Patch", err))
		}
		err = CheckVariableAllowedRules(variable, allowedPipelines, nil, allowedEnvironments)
		if err != nil {
			t.Fatal(err)
		}
		*out = *variable
	}
}

func testVariableAllowedRulesClear(client *buddy.Client, workspace *buddy.Workspace, out *buddy.Variable) func(t *testing.T) {
	return func(t *testing.T) {
		// a list left nil is not sent and keeps its rules; an empty one removes them
		allowedPipelines := []*buddy.VariableAllowedPipeline{}
		ops := buddy.VariableOps{
			AllowedPipelines: &allowedPipelines,
		}
		variable, _, err := client.VariableService.Update(workspace.Domain, out.Id, &ops)
		if err != nil {
			t.Fatal(ErrorFormatted("VariableService.Patch", err))
		}
		err = CheckVariableAllowedRules(variable, nil, nil, out.AllowedEnvironments)
		if err != nil {
			t.Fatal(err)
		}
		allowedEnvironments := []*buddy.VariableAllowedEnvironment{}
		ops = buddy.VariableOps{
			AllowedEnvironments: &allowedEnvironments,
		}
		variable, _, err = client.VariableService.Update(workspace.Domain, out.Id, &ops)
		if err != nil {
			t.Fatal(ErrorFormatted("VariableService.Patch", err))
		}
		err = CheckVariableAllowedRules(variable, nil, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		*out = *variable
	}
}

func TestVariableAllowedRules(t *testing.T) {
	seed, err := SeedInitialData(&SeedOps{
		workspace: true,
		project:   true,
		pipeline:  true,
	})
	if err != nil {
		t.Fatal(ErrorFormatted("SeedInitialData", err))
	}
	projectEnv, err := createTestEnvironment(seed.Client, seed.Workspace.Domain, seed.Project.Name)
	if err != nil {
		t.Fatal(ErrorFormatted("EnvironmentService.Create", err))
	}
	workspaceEnv, err := createTestEnvironment(seed.Client, seed.Workspace.Domain, "")
	if err != nil {
		t.Fatal(ErrorFormatted("EnvironmentService.Create", err))
	}
	var variable buddy.Variable
	t.Run("Create", testVariableAllowedRulesCreate(seed.Client, seed.Workspace, seed.Project, seed.Pipeline, projectEnv, workspaceEnv, &variable))
	t.Run("UpdateToActionRule", testVariableAllowedRulesUpdate(seed.Client, seed.Workspace, seed.Project, seed.Pipeline, workspaceEnv, &variable))
	t.Run("Get", testVariableAllowedRulesGet(seed.Client, seed.Workspace, &variable))
	t.Run("Clear", testVariableAllowedRulesClear(seed.Client, seed.Workspace, &variable))
	t.Run("Delete", testVariableDelete(seed.Client, seed.Workspace, &variable))
}

func testVariableAllowedRulesGet(client *buddy.Client, workspace *buddy.Workspace, out *buddy.Variable) func(t *testing.T) {
	return func(t *testing.T) {
		variable, _, err := client.VariableService.Get(workspace.Domain, out.Id)
		if err != nil {
			t.Fatal(ErrorFormatted("VariableService.Get", err))
		}
		err = CheckVariableAllowedRules(variable, out.AllowedPipelines, out.AllowedSandboxes, out.AllowedEnvironments)
		if err != nil {
			t.Fatal(err)
		}
	}
}
