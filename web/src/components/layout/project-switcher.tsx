import { useEffect, useState } from 'react'
import { Link } from '@tanstack/react-router'
import { Check, ChevronsUpDown, FolderKanban, Layers, Plus } from 'lucide-react'
import { toast } from 'sonner'
import { listProjects, type Project } from '@/api/project'
import { useProjectStore } from '@/stores/project-store'
import { useIsAdmin } from '@/hooks/use-is-admin'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
  CommandSeparator,
} from '@/components/ui/command'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'

export function ProjectSwitcher() {
  const [open, setOpen] = useState(false)
  const [projects, setProjects] = useState<Project[]>([])
  const [isLoading, setIsLoading] = useState(false)
  const current = useProjectStore((s) => s.project.current)
  const setCurrent = useProjectStore((s) => s.project.setCurrent)
  const isAdmin = useIsAdmin()

  useEffect(() => {
    const timer = setTimeout(async () => {
      setIsLoading(true)
      try {
        // 独立项目表；没有项目时菜单为空并提示
        const res = await listProjects({ Page: 1, PageSize: 100 })
        setProjects(res.data ?? [])
      } catch (error) {
        toast.error(
          error instanceof Error ? error.message : '获取项目列表失败'
        )
      } finally {
        setIsLoading(false)
      }
    }, 0)
    return () => clearTimeout(timer)
  }, [])

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          variant='outline'
          size='sm'
          role='combobox'
          aria-expanded={open}
          aria-label='切换项目'
          className='h-8 max-w-56 justify-between gap-2'
        >
          <FolderKanban className='size-4 shrink-0 opacity-70' />
          <span className='truncate'>
            {current?.Name ?? '全部项目'}
          </span>
          <ChevronsUpDown className='size-3.5 shrink-0 opacity-60' />
        </Button>
      </PopoverTrigger>
      <PopoverContent className='w-64 p-0' align='end'>
        <Command>
          <CommandInput placeholder='搜索项目…' />
          <CommandList>
            <CommandEmpty>
              {isLoading ? '加载中…' : '暂无项目，请先在「权限管理 → 项目管理」创建'}
            </CommandEmpty>
            <CommandGroup heading='项目'>
              <CommandItem
                value='__all__'
                onSelect={() => {
                  setCurrent(null)
                  setOpen(false)
                }}
                className='gap-2'
              >
                <Layers className='size-4' />
                <span>全部项目</span>
                <Check
                  className={cn(
                    'ms-auto size-4',
                    current ? 'opacity-0' : 'opacity-100'
                  )}
                />
              </CommandItem>
              {projects.map((project) => {
                const selected = current?.Id === project.id
                return (
                  <CommandItem
                    key={project.id}
                    value={`${project.name} ${project.code}`}
                    onSelect={() => {
                      setCurrent({
                        Id: project.id,
                        Name: project.name,
                        Code: project.code,
                      })
                      setOpen(false)
                    }}
                    className='gap-2'
                  >
                    <FolderKanban className='size-4 opacity-70' />
                    <span className='truncate'>{project.name}</span>
                    <span className='truncate text-xs text-muted-foreground'>
                      {project.code}
                    </span>
                    <Check
                      className={cn(
                        'ms-auto size-4',
                        selected ? 'opacity-100' : 'opacity-0'
                      )}
                    />
                  </CommandItem>
                )
              })}
            </CommandGroup>
            {isAdmin && (
              <>
                <CommandSeparator />
                <CommandGroup>
                  <CommandItem asChild>
                    <Link
                      to='/permissions/projects'
                      onClick={() => setOpen(false)}
                      className='gap-2'
                    >
                      <Plus className='size-4' />
                      项目管理
                    </Link>
                  </CommandItem>
                </CommandGroup>
              </>
            )}
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
  )
}
