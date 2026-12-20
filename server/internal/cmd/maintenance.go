package cmd

import (
	"context"
	"os"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/password"
	"stacktpl/server/internal/library/storage"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/migrations"
)

const (
	adminEmail = "admin@example.com"
	adminName  = "系统管理员"
)

// RunMaintenance 处理 --migrate / --seed / --init 等无 HTTP 的维护命令。
func RunMaintenance(ctx context.Context, args []string) {
	doMigrate, doSeed := false, false
	for _, arg := range args {
		switch strings.TrimSpace(arg) {
		case "--migrate":
			doMigrate = true
		case "--seed":
			doSeed = true
		case "--init":
			doMigrate, doSeed = true, true
		case "-h", "--help":
			g.Log().Print(ctx, "用法: server [--migrate] [--seed] [--init]")
			return
		default:
			g.Log().Fatal(ctx, "未知参数: "+arg)
		}
	}
	cfg, err := config.Load()
	if err != nil {
		g.Log().Fatal(ctx, err)
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		g.Log().Fatal(ctx, err)
	}
	if doMigrate {
		if err = migrations.Apply(ctx); err != nil {
			g.Log().Fatal(ctx, err)
		}
		g.Log().Print(ctx, "✓ 数据库迁移完成")
	}
	if doSeed {
		if err = Seed(ctx); err != nil {
			g.Log().Fatal(ctx, err)
		}
		g.Log().Print(ctx, "✓ 初始数据完成")
	}
}

// Seed 幂等写入初始管理员、管理员角色与关联关系，并初始化对象存储桶。
func Seed(ctx context.Context) error {
	now := gtime.Now()
	roleCols := dao.SysRole.Columns()
	roleRecord, err := dao.SysRole.Ctx(ctx).Where(roleCols.Name, adminName).WhereNull(roleCols.DeletedAt).One()
	if err != nil {
		return err
	}
	roleID := ""
	if roleRecord.IsEmpty() {
		roleID = ids.New()
		if _, err = dao.SysRole.Ctx(ctx).Data(do.SysRole{
			Id: roleID, Name: adminName, Sort: 0, Status: 1, Remark: "系统管理员",
			CreatedAt: now, UpdatedAt: now,
		}).Insert(); err != nil {
			return err
		}
	} else {
		roleID = roleRecord[roleCols.Id].String()
	}

	userCols := dao.SysUser.Columns()
	userRecord, err := dao.SysUser.Ctx(ctx).Where(userCols.Email, adminEmail).WhereNull(userCols.DeletedAt).One()
	if err != nil {
		return err
	}
	userID := ""
	if userRecord.IsEmpty() {
		plain := strings.TrimSpace(os.Getenv("INITIAL_ADMIN_PASSWORD"))
		if len(plain) < 8 || len(plain) > 128 {
			return gerror.NewCode(consts.CodeBadRequest,
				"首次创建管理员需要在 .env.local 设置 INITIAL_ADMIN_PASSWORD（8 至 128 字符）")
		}
		hash, hashErr := password.Hash(plain)
		if hashErr != nil {
			return hashErr
		}
		userID = ids.New()
		if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
			Id: userID, Name: adminName, Email: adminEmail, EmailVerified: 1, Status: 1,
			CreatedAt: now, UpdatedAt: now,
		}).Insert(); err != nil {
			return err
		}
		if _, err = dao.SysAccount.Ctx(ctx).Data(do.SysAccount{
			Id: ids.New(), Identifier: adminEmail, Provider: "credential", UserId: userID,
			Password: hash, Status: 1, CreatedAt: now, UpdatedAt: now,
		}).Insert(); err != nil {
			return err
		}
	} else {
		userID = userRecord[userCols.Id].String()
	}

	ruleCols := dao.SysCasbinRule.Columns()
	ruleCount, err := dao.SysCasbinRule.Ctx(ctx).
		Where(ruleCols.Ptype, "g").
		Where(ruleCols.V0, "user:"+userID).
		Where(ruleCols.V1, "role:"+roleID).
		Count()
	if err != nil {
		return err
	}
	if ruleCount == 0 {
		if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
			Id: ids.New(), Ptype: "g", V0: "user:" + userID, V1: "role:" + roleID, V2: "",
			Status: 1, CreatedAt: now, UpdatedAt: now,
		}).Insert(); err != nil {
			return err
		}
	}

	if client, storageErr := storage.Get(); storageErr == nil {
		if bucketErr := client.EnsureBuckets(ctx); bucketErr != nil {
			g.Log().Warningf(ctx, "初始化对象存储桶失败: %v", bucketErr)
		}
	} else {
		g.Log().Warningf(ctx, "跳过对象存储桶初始化: %v", storageErr)
	}
	return nil
}
