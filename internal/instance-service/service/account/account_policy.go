package account

import (
	"fmt"
	"strings"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
)

func normalizeAccountCategory(category, accountType string) string {
	category = strings.ToLower(strings.TrimSpace(category))
	if category != "" {
		return category
	}
	switch accountType {
	case constant.ACCOUNT_BUSINESS_R_TYPE, constant.ACCOUNT_BUSINESS_RW_TYPE:
		return constant.ACCOUNT_CATEGORY_BUSINESS
	case constant.ACCOUNT_QUERY_TYPE, constant.ACCOUNT_CHANGE_TYPE, constant.ACCOUNT_ADMIN_TYPE:
		return constant.ACCOUNT_CATEGORY_SYS
	default:
		return category
	}
}

func validateAccountType(category, accountType string) error {
	switch category {
	case constant.ACCOUNT_CATEGORY_BUSINESS:
		if accountType != constant.ACCOUNT_BUSINESS_R_TYPE && accountType != constant.ACCOUNT_BUSINESS_RW_TYPE {
			return fmt.Errorf("%w: 业务账号 %s", ErrAccountTypeInvalid, accountType)
		}
	case constant.ACCOUNT_CATEGORY_SYS:
		if accountType != constant.ACCOUNT_QUERY_TYPE && accountType != constant.ACCOUNT_CHANGE_TYPE {
			return fmt.Errorf("%w: 系统账号 %s", ErrAccountTypeInvalid, accountType)
		}
	default:
		return fmt.Errorf("%w: %s", ErrAccountCategoryInvalid, category)
	}
	return nil
}

func isSystemAccount(account *model.Account) bool {
	if account == nil {
		return false
	}
	if account.AccountCategory == constant.ACCOUNT_CATEGORY_SYS {
		return true
	}
	switch account.AccountType {
	case constant.ACCOUNT_QUERY_TYPE, constant.ACCOUNT_CHANGE_TYPE, constant.ACCOUNT_ADMIN_TYPE:
		return true
	default:
		return false
	}
}

func normalizeLifecycle(lifecycle string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(lifecycle)) {
	case constant.ACCOUNT_LIFECYCLE_ACTIVE, "活跃", "enabled":
		return constant.ACCOUNT_LIFECYCLE_ACTIVE, nil
	case constant.ACCOUNT_LIFECYCLE_DISABLED, "禁用", "locked":
		return constant.ACCOUNT_LIFECYCLE_DISABLED, nil
	default:
		return "", fmt.Errorf("%w: %s", ErrAccountLifecycleInvalid, lifecycle)
	}
}
