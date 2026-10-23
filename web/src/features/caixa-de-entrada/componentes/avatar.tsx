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
      <span className="absolute -right-0.5 -bottom-0.5 grid size-5 place-items-center rounded-full bg-card ring-2 ring-card">
        <IconeCanal canal={canal} className="size-3.5" />
      </span>
    </span>
  );
}
