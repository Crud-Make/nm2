import { cn } from "cn";

import type { Chave } from "../api/chaves";
import { dataDaTroca, estadoEmFrase, origemEmFrase, PROVEDORES } from "../formatacao";
import { RemoverChave } from "./remover-chave";
import { TrocarChave } from "./trocar-chave";

export function LinhaDaChave({ chave }: { chave: Chave }) {
  const { nome, uso } = PROVEDORES[chave.provedor];
  const origem = origemEmFrase(chave);
  return (
    <li className="space-y-3 py-4">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h2 className="text-sm font-semibold">
          {nome} <span className="font-normal text-muted-foreground">— {uso}</span>
        </h2>
        <span
          className={cn(
            "text-sm font-medium",
            chave.estado === "configurada" ? "text-foreground" : "text-destructive",
          )}
        >
          {estadoEmFrase(chave)}
        </span>
      </div>
      <Detalhes chave={chave} origem={origem} />
      <TrocarChave provedor={chave.provedor} />
      {chave.origem === "tela" && <RemoverChave provedor={chave.provedor} />}
    </li>
  );
}

function Detalhes({ chave, origem }: { chave: Chave; origem: string | undefined }) {
  if (chave.final === undefined && origem === undefined) return null;
  return (
    <p className="text-sm text-muted-foreground">
      {chave.final !== undefined && (
        <span className="tabular-nums">termina em ••••{chave.final}</span>
      )}
      {origem !== undefined && <span>, {origem}</span>}
      {chave.trocadaPor !== undefined && chave.trocadaEm !== undefined && (
        <span>
          {" "}
          · trocada por {chave.trocadaPor} em {dataDaTroca(chave.trocadaEm)}
        </span>
      )}
    </p>
  );
}
