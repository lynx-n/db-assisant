import { create } from 'zustand'
import type { Organization } from '@/api/project'

const PROJECT_KEY = 'currentProject'

export type CurrentProject = Pick<Organization, 'Id' | 'Name' | 'Code'>

function readProject(): CurrentProject | null {
  const raw = localStorage.getItem(PROJECT_KEY)
  if (!raw) return null
  try {
    return JSON.parse(raw) as CurrentProject
  } catch {
    return null
  }
}

interface ProjectState {
  project: {
    /** null 表示「全部项目」 */
    current: CurrentProject | null
    setCurrent: (project: CurrentProject | null) => void
  }
}

export const useProjectStore = create<ProjectState>()((set) => ({
  project: {
    current: readProject(),
    setCurrent: (current) => {
      if (current) localStorage.setItem(PROJECT_KEY, JSON.stringify(current))
      else localStorage.removeItem(PROJECT_KEY)
      set((state) => ({ ...state, project: { ...state.project, current } }))
    },
  },
}))
