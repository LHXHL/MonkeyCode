import { useState } from "react"
import { UnfoldMoreIcon } from "@hugeicons/core-free-icons"
import { HugeiconsIcon } from "@hugeicons/react"
import { useTranslation } from "react-i18next"

import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import {
  Popover,
  PopoverContent,
  PopoverHeader,
  PopoverTitle,
  PopoverTrigger,
} from "@/components/ui/popover"
import { ScrollArea } from "@/components/ui/scroll-area"
import type { SkillTag } from "@/lib/skill-tags"
import { cn } from "@/lib/utils"

export function SkillTagSelect({
  id,
  open,
  options,
  placeholder,
  value,
  filterMode = false,
  disabled = false,
  onOpenChange,
  onValueChange,
}: {
  id: string
  open: boolean
  options: SkillTag[]
  placeholder: string
  value: string[]
  filterMode?: boolean
  disabled?: boolean
  onOpenChange: (open: boolean) => void
  onValueChange: (value: string[]) => void
}) {
  const { t } = useTranslation()
  const [searchQuery, setSearchQuery] = useState("")
  const selected = new Set(value)
  const summary = options
    .filter((tag) => selected.has(tag.id))
    .map((tag) => tag.name)
    .join(", ")
  const normalizedQuery = searchQuery.trim().toLocaleLowerCase()
  const filteredOptions = normalizedQuery
    ? options.filter((tag) =>
        tag.name.toLocaleLowerCase().includes(normalizedQuery)
      )
    : options

  const selectVisible = (action: "all" | "invert") => {
    const next = new Set(value)
    for (const { id } of filteredOptions) {
      if (action === "invert" && selected.has(id)) next.delete(id)
      else next.add(id)
    }
    onValueChange([...next])
  }

  const handleOpenChange = (nextOpen: boolean) => {
    if (!nextOpen) {
      setSearchQuery("")
    }
    onOpenChange(nextOpen)
  }

  const setChecked = (tagId: string, checked: boolean) => {
    onValueChange(
      checked
        ? [...value, tagId]
        : value.filter((selectedId) => selectedId !== tagId)
    )
  }

  return (
    <Popover modal={false} open={open} onOpenChange={handleOpenChange}>
      <PopoverTrigger
        render={
          <Button
            className={cn(
              "w-full min-w-0 justify-between font-normal",
              filterMode && "border-input bg-transparent dark:bg-input/30"
            )}
            disabled={disabled}
            aria-label={filterMode ? [placeholder, summary].filter(Boolean).join(": ") : undefined}
            id={id}
            type="button"
            variant="outline"
          />
        }
      >
        <span
          className={cn("truncate", filterMode && "flex-1 text-start", !summary && "text-muted-foreground")}
          title={summary || placeholder}
        >
          {summary || placeholder}
        </span>
        <HugeiconsIcon icon={UnfoldMoreIcon} data-icon="inline-end" />
      </PopoverTrigger>
      <PopoverContent
        align="start"
        className={cn(
          "max-h-[min(18rem,var(--available-height,100vh))] w-[var(--anchor-width)] gap-1 p-1",
          filterMode && "w-64 max-w-[calc(100vw-2rem)]"
        )}
      >
        <PopoverHeader className="sr-only">
          <PopoverTitle>{filterMode ? placeholder : t("pages.skills.tags")}</PopoverTitle>
        </PopoverHeader>
        {options.length > 0 && (
          <Input
            aria-label={t("pages.skills.searchTagsPlaceholder")}
            autoFocus
            className="shrink-0"
            placeholder={t("pages.skills.searchTagsPlaceholder")}
            type="search"
            value={searchQuery}
            onChange={(event) => setSearchQuery(event.target.value)}
          />
        )}
        {filterMode && (options.length > 0 || value.length > 0) && (
          <div className="flex shrink-0 items-center gap-1">
            <Button
              type="button"
              size="xs"
              variant="ghost"
              disabled={disabled || filteredOptions.every((tag) => selected.has(tag.id))}
              onClick={() => selectVisible("all")}
            >
              {t("resources.selectAllTags")}
            </Button>
            <Button
              type="button"
              size="xs"
              variant="ghost"
              disabled={disabled || filteredOptions.length === 0}
              onClick={() => selectVisible("invert")}
            >
              {t("resources.invertTags")}
            </Button>
            <Button
              type="button"
              size="xs"
              variant="ghost"
              className="ms-auto text-muted-foreground"
              disabled={disabled}
              onClick={() => {
                if (value.length > 0) onValueChange([])
              }}
            >
              {t("resources.clearTagFilter")}
            </Button>
          </div>
        )}
        {filteredOptions.length > 0 ? (
          <ScrollArea className="flex min-h-0 max-h-56 w-full flex-col [&_[data-slot=scroll-area-viewport]]:min-h-0">
            {filteredOptions.map((tag) => {
              const checkboxId = `${id}-${tag.id}`
              return (
                <label
                  className="flex cursor-pointer items-center gap-2 rounded-md py-1.5 pe-3 ps-2 hover:bg-muted"
                  htmlFor={checkboxId}
                  key={tag.id}
                >
                  <Checkbox
                    disabled={disabled}
                    checked={selected.has(tag.id)}
                    id={checkboxId}
                    onCheckedChange={(checked) => {
                      setChecked(tag.id, checked)
                    }}
                  />
                  <span className="truncate">{tag.name}</span>
                </label>
              )
            })}
          </ScrollArea>
        ) : (
          <p className="px-2 py-6 text-center text-muted-foreground">
            {t(
              options.length > 0
                ? "pages.skills.noMatchingTags"
                : "pages.skills.noAvailableTags"
            )}
          </p>
        )}
      </PopoverContent>
    </Popover>
  )
}
