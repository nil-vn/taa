import type { LucideIcon, LucideProps } from "lucide-react"

type IconProps = Omit<LucideProps, "aria-hidden" | "aria-label" | "role"> & {
  icon: LucideIcon
  label?: string
}

function Icon({
  icon: IconComponent,
  label,
  size = 16,
  strokeWidth = 2,
  ...props
}: IconProps) {
  const accessibilityProps = label
    ? { "aria-label": label, role: "img" as const }
    : { "aria-hidden": true as const }

  return (
    <IconComponent
      focusable="false"
      size={size}
      strokeWidth={strokeWidth}
      {...accessibilityProps}
      {...props}
    />
  )
}

export { Icon, type IconProps }
