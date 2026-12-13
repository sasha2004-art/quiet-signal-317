import { computed, useAttrs, type ComputedRef } from "vue";

type ReactProps = Record<string, unknown>;

function normalizeClass(value: unknown): string {
  if (!value) return "";
  if (typeof value === "string") return value;
  if (Array.isArray(value)) return value.map(normalizeClass).filter(Boolean).join(" ");
  if (typeof value === "object") {
    return Object.entries(value as Record<string, unknown>)
      .filter(([, enabled]) => Boolean(enabled))
      .map(([name]) => name)
      .join(" ");
  }
  return "";
}

function kebabToCamel(name: string): string {
  return name.replace(/-(\w)/g, (_, char: string) => char.toUpperCase());
}

function normalizeStyle(value: unknown): Record<string, unknown> | undefined {
  if (!value) return undefined;
  if (typeof value === "string") {
    const result: Record<string, unknown> = {};
    for (const part of value.split(";")) {
      const [rawName, ...rawValue] = part.split(":");
      const name = rawName?.trim();
      const val = rawValue.join(":").trim();
      if (name && val) result[kebabToCamel(name)] = val;
    }
    return result;
  }
  if (Array.isArray(value)) {
    return value.reduce<Record<string, unknown>>((acc, item) => {
      const normalized = normalizeStyle(item);
      return normalized ? { ...acc, ...normalized } : acc;
    }, {});
  }
  if (typeof value === "object") return value as Record<string, unknown>;
  return undefined;
}

export function useGravityProps(extra: () => ReactProps = () => ({})): ComputedRef<ReactProps> {
  const attrs = useAttrs();
  return computed(() => {
    const { class: className, style, ...rest } = attrs;
    const props: ReactProps = { ...rest, ...extra() };
    const normalizedClassName = normalizeClass(className);
    if (normalizedClassName) props.className = normalizedClassName;
    const normalizedStyle = normalizeStyle(style);
    if (normalizedStyle) props.style = normalizedStyle;
    return props;
  });
}
