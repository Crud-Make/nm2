import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { EstadoErro, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import {
  useAjustarOpcao,
  useCriarOpcao,
  useOpcoes,
  useOrdenar,
  type Opcao,
  type TipoDeLista,
} from "../api/listas";

function LinhaDaOpcao({
  opcao,
  tipo,
  aoMover,
  primeira,
  ultima,
}: {
  opcao: Opcao;
  tipo: TipoDeLista;
  aoMover: (passo: -1 | 1) => void;
  primeira: boolean;
  ultima: boolean;
}) {
  const ajustar = useAjustarOpcao(tipo);
  const [nome, setNome] = useState(opcao.rotulo);
  const mudou = nome.trim() !== "" && nome.trim() !== opcao.rotulo;

  return (
    <li className="flex h-10 items-center gap-2 px-2">
      <input
        type="checkbox"
        className="size-4 shrink-0"
        checked={opcao.ativa}
        disabled={ajustar.isPending}
        onChange={(e) =>
          ajustar.mutate({ id: opcao.id, ativa: e.target.checked })
        }
        aria-label={`Usar ${opcao.rotulo}`}
      />
      <Input
        value={nome}
        maxLength={80}
        onChange={(e) => setNome(e.target.value)}
        className={opcao.ativa ? "h-7 text-[13px]" : "h-7 text-[13px] text-muted-foreground"}
        aria-label={`Nome de ${opcao.rotulo}`}
      />
      {opcao.propria && (
        <span className="shrink-0 text-xs text-muted-foreground">
          do escritório
        </span>
      )}
      {mudou && (
        <Button
          variante="contorno"
          className="h-7 shrink-0 px-2.5 text-xs"
          disabled={ajustar.isPending}
          onClick={() => ajustar.mutate({ id: opcao.id, rotulo: nome.trim() })}
        >
          Salvar
        </Button>
      )}
      <Button
        variante="fantasma"
        className="h-7 w-7 shrink-0 px-0"
        disabled={primeira}
        onClick={() => aoMover(-1)}
        aria-label={`Subir ${opcao.rotulo}`}
      >
        ↑
      </Button>
      <Button
        variante="fantasma"
        className="h-7 w-7 shrink-0 px-0"
        disabled={ultima}
        onClick={() => aoMover(1)}
        aria-label={`Descer ${opcao.rotulo}`}
      >
        ↓
      </Button>
      {ajustar.isError && (
        <span role="alert" className="shrink-0 text-xs text-destructive">
          Não salvou
        </span>
      )}
    </li>
  );
}

export function UmaLista({
  tipo,
  explicacao,
}: {
  tipo: TipoDeLista;
  explicacao: string;
}) {
  const consulta = useOpcoes(tipo);
  const criar = useCriarOpcao(tipo);
  const ordenar = useOrdenar(tipo);
  const [nova, setNova] = useState("");

  if (consulta.isPending)
    return (
      <div className="space-y-2">
        <Esqueleto className="h-9" />
        <Esqueleto className="h-9" />
        <Esqueleto className="h-9" />
      </div>
    );
  if (consulta.isError)
    return (
      <EstadoErro
        mensagem="Não foi possível ler a lista."
        aoTentar={() => void consulta.refetch()}
      />
    );

  const opcoes = consulta.data;
  const ligadas = opcoes.filter((o) => o.ativa).length;

  function mover(i: number, passo: -1 | 1) {
    const ids = opcoes.map((o) => o.id);
    const [movido] = ids.splice(i, 1);
    if (movido === undefined) return;
    ids.splice(i + passo, 0, movido);
    ordenar.mutate(ids);
  }

  function acrescentar() {
    const rotulo = nova.trim();
    if (!rotulo) return;
    criar.mutate(rotulo, { onSuccess: () => setNova("") });
  }

  return (
    <div className="space-y-2">
      <p className="text-xs text-muted-foreground">
        {explicacao} {ligadas} de {opcoes.length} em uso.
      </p>
      <ul className="divide-y rounded-lg border bg-card">
        {opcoes.map((o, i) => (
          <LinhaDaOpcao
            key={o.id}
            opcao={o}
            tipo={tipo}
            primeira={i === 0 || ordenar.isPending}
            ultima={i === opcoes.length - 1 || ordenar.isPending}
            aoMover={(passo) => mover(i, passo)}
          />
        ))}
      </ul>
      <form
        className="flex gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          acrescentar();
        }}
      >
        <Input
          value={nova}
          maxLength={80}
          onChange={(e) => setNova(e.target.value)}
          placeholder="Nova opção"
          className="h-8 text-[13px]"
          aria-label="Nova opção"
        />
        <Button
          type="submit"
          variante="contorno"
          className="h-8 shrink-0"
          disabled={!nova.trim() || criar.isPending}
        >
          Acrescentar
        </Button>
      </form>
      {criar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {ehStatus(criar.error, 409)
            ? "Essa opção já existe."
            : "Não foi possível acrescentar."}
        </p>
      )}
      {ordenar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível mudar a ordem.
        </p>
      )}
    </div>
  );
}
