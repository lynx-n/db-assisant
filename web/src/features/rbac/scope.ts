/** 作用域标签：组织 / 项目（不再有租户层级） */
export const SCOPE_LABEL: Record<string, string> = {
  organization: '组织',
  project: '项目',
}

/** 组织形态，仅用于展示 */
export const ORG_KIND_LABEL: Record<string, string> = {
  group: '集团',
  company: '公司',
  department: '部门',
  team: '团队',
  business_unit: '事业部',
  project: '项目',
}

/** 与后端 scopeAllowed 保持一致：该节点允许授予哪些 role.scope */
/** 某个作用域允许的角色 scope */
export function compatibleScopesForScopeType(scopeType?: string): string[] {
  switch (scopeType) {
    case 'organization':
      return ['organization', '']
    case 'project':
      return ['project']
    default:
      return []
  }
}

export function scopeLabel(scopeType?: string) {
  if (!scopeType) return '—'
  return SCOPE_LABEL[scopeType] ?? scopeType
}

export function orgKindLabel(kind?: string) {
  if (!kind) return '—'
  return ORG_KIND_LABEL[kind] ?? kind
}
