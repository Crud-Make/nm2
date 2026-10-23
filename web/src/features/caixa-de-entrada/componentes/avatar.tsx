import { cn } from "cn";

import type { Canal } from "@/api/tipos";

import { iniciais } from "../formatacao";
import { IconeCanal } from "./icones";

// na lista, o contato do Instagram ganha o anel degradê do Instagram
export function Avatar({
  nome,
  canal,
  pequeno = false,
}: {
  nome: string;
  canal: Canal;
  pequeno?: boolean;
}) {
  const comAnel = !pequeno && canal === "instagram";
  return (
    <span
      className={cn(
        "relative shrink-0 rounded-full",
        pequeno ? "size-9" : "size-10",
        comAnel && "p-0.5 anel-instagram",
      )}
    >
      <span
        aria-hidden
        className={cn(
          "grid size-full place-items-center rounded-full bg-avatar text-[13px] font-semibold text-texto-2",
          comAnel && "border-2 border-card",
        )}
      >
        {iniciais(nome)}
      </span>
      <span className="absolute -right-0.5 -bottom-0.5 grid size-4 place-items-center rounded-full bg-card ring-2 ring-card">
        <IconeCanal canal={canal} className="size-3" />
      </span>
    </span>
  );
}
