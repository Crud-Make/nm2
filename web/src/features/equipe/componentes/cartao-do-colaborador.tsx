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
    <li className="flex items-center gap-3 rounded-lg border bg-card p-4">
      <span
        aria-hidden
        className="grid h-11 w-11 shrink-0 place-items-center rounded-full bg-primary/15 text-sm font-medium text-primary"
      >
        {iniciais(pessoa.nome)}
      </span>
      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-medium">
          {nomeVisivel(pessoa.nome)}
        </p>
        <p className="text-xs text-muted-foreground">
          {rotuloDoPapel(pessoa.papel)}
          {!admin &&
            pessoa.areas.length > 0 &&
            ` · ${pessoa.areas.map(rotuloDaArea).join(", ")}`}
        </p>
        {admin && <AreasDoColaborador pessoa={pessoa} />}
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
