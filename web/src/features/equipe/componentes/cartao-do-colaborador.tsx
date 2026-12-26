import { Esqueleto } from "@/ui/estado";

import type { Colaborador } from "../api/equipe";
import { iniciais, nomeVisivel, rotuloDoPapel } from "../rotulos";
import { AreasDoColaborador, rotuloDaArea } from "./areas-do-colaborador";

interface Props {
  pessoa: Colaborador;
  concluidas: number | undefined;
  carregando: boolean;
  admin: boolean;
}

export function CartaoDoColaborador({
  pessoa,
  concluidas,
  carregando,
  admin,
}: Props) {
  return (
    <li className="flex min-h-10 flex-wrap items-center gap-x-3 gap-y-1 px-3 py-1.5 hover:bg-pairar">
      <span
        aria-hidden
        className="grid h-7 w-7 shrink-0 place-items-center rounded-full bg-primary/15 text-[11px] font-medium text-primary"
      >
        {iniciais(pessoa.nome)}
      </span>
      <p
        className="w-56 min-w-0 truncate text-[13px] font-medium"
        title={pessoa.nome}
      >
        {nomeVisivel(pessoa.nome)}
      </p>
      <p className="w-28 shrink-0 truncate text-xs text-muted-foreground">
        {rotuloDoPapel(pessoa.papel)}
      </p>
      <div className="min-w-0 flex-1">
        {admin ? (
          <AreasDoColaborador pessoa={pessoa} />
        ) : (
          <p className="truncate text-xs text-muted-foreground">
            {pessoa.areas.map(rotuloDaArea).join(", ")}
          </p>
        )}
      </div>
      <Contagem valor={concluidas} carregando={carregando} />
    </li>
  );
}

function Contagem({
  valor,
  carregando,
}: {
  valor: number | undefined;
  carregando: boolean;
}) {
  if (carregando) return <Esqueleto className="h-5 w-8 shrink-0" />;
  if (valor === undefined) return <Indisponivel />;
  return (
    <span className="shrink-0 rounded-md bg-muted px-2 py-0.5 font-mono text-xs tabular-nums">
      {valor}
    </span>
  );
}

function Indisponivel() {
  return (
    <span
      title="ainda não disponível"
      className="shrink-0 rounded-md bg-muted px-2 py-0.5 font-mono text-xs text-muted-foreground"
    >
      —<span className="sr-only"> ainda não disponível</span>
    </span>
  );
}
