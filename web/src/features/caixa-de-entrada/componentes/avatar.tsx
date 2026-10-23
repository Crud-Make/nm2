import { cn } from "cn";

import type { Canal } from "@/api/tipos";

import { iniciais } from "../formatacao";
import { IconeCanal } from "./icones";

export function Avatar({
  nome,
  canal,
  pequeno = false,
}: {
  nome: string;
  canal: Canal;
  pequeno?: boolean;
}) {
  return (
    <span className={cn("relative shrink-0", pequeno ? "size-9" : "size-11")}>
      <span
        aria-hidden
        className={cn(
          "grid size-full place-items-center rounded-full bg-primary/10 font-semibold text-primary",
          pequeno ? "text-xs" : "text-sm",
        )}
      >
        {iniciais(nome)}
      </span>
      <span
        className={cn(
          "absolute -right-1 -bottom-1 grid place-items-center rounded-full bg-card ring-2 ring-card",
          pequeno ? "size-4" : "size-5",
        )}
      >
        <IconeCanal canal={canal} className={pequeno ? "size-3" : "size-3.5"} />
      </span>
    </span>
  );
}
