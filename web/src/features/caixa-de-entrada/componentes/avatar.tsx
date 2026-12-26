import { cn } from "cn";

import type { Canal } from "@/api/tipos";

import { iniciais } from "../formatacao";
import { IconeCanal } from "./icones";

// na lista, o contato do Instagram ganha o anel degradê do Instagram
export function Avatar({
  nome,
  canal,
  pequeno = false,
  mini = false,
}: {
  nome: string;
  canal: Canal;
  pequeno?: boolean;
  // mini: 26 px, na linha densa da lista (spec 098)
  mini?: boolean;
}) {
  const comAnel = !pequeno && !mini && canal === "instagram";
  return (
    <span
      className={cn(
        "relative shrink-0 rounded-full",
        mini ? "size-[26px]" : pequeno ? "size-9" : "size-10",
        mini && canal === "instagram" && "ring-1 ring-[#dd2a7b]/50",
        comAnel && "p-0.5 anel-instagram",
      )}
    >
      <span
        aria-hidden
        className={cn(
          "grid size-full place-items-center rounded-full bg-avatar font-semibold text-texto-2",
          mini ? "text-[10px]" : "text-[13px]",
          comAnel && "border-2 border-card",
        )}
      >
        {iniciais(nome)}
      </span>
      <SeloDoCanal canal={canal} mini={mini} />
    </span>
  );
}

function SeloDoCanal({ canal, mini }: { canal: Canal; mini: boolean }) {
  return (
    <span
      className={cn(
        "absolute -right-0.5 -bottom-0.5 grid place-items-center rounded-full bg-card ring-2 ring-card",
        mini ? "size-3" : "size-4",
      )}
    >
      <IconeCanal canal={canal} className={mini ? "size-2.5" : "size-3"} />
    </span>
  );
}
