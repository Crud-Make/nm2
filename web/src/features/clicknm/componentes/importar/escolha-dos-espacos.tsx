import type { UseQueryResult } from "@tanstack/react-query";
import type { ReactNode } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import type { EspacoClickUp } from "../../api/importacoes";
import { contarEspacos, erroDoCadastrado } from "./textos";

interface Props {
  consulta: Pick<UseQueryResult<EspacoClickUp[]>, "data" | "error" | "isFetching">;
  marcados: string[];
  aoMarcar: (ids: string[]) => void;
  aoTentar: () => void;
  criando: boolean;
  aoContar: () => void;
  // o que mais a pessoa decide antes de contar; só aparece quando há espaço para marcar
  children: ReactNode;
}

// começa sem nenhum marcado: só entra o que a pessoa escolheu (spec 102, cenário 1)
export function EscolhaDosEspacos({ consulta, aoTentar, ...escolha }: Props) {
  const erro = erroDoCadastrado(consulta.error, "Não foi possível carregar os espaços do ClickUp.");
  if (erro !== undefined && !consulta.isFetching) {
    return <EstadoErro mensagem={erro} aoTentar={aoTentar} />;
  }
  if (consulta.data === undefined) {
    return (
      <Carregando rotulo="Carregando os espaços">
        <Esqueleto className="h-24" />
      </Carregando>
    );
  }
  if (consulta.data.length === 0) {
    return (
      <p className="text-[13px] text-muted-foreground">
        O token cadastrado não vê nenhum espaço neste workspace.
      </p>
    );
  }
  return <Marcacao itens={consulta.data} {...escolha} />;
}

type MarcacaoProps = Omit<Props, "consulta" | "aoTentar"> & { itens: EspacoClickUp[] };

function Marcacao({ itens, marcados, aoMarcar, criando, aoContar, children }: MarcacaoProps) {
  const quantos = marcados.length;
  return (
    <div className="flex flex-col gap-3">
      <Caixas itens={itens} marcados={marcados} aoMarcar={aoMarcar} />
      {children}
      <Aviso />
      <Button className="h-9 self-start" disabled={quantos === 0 || criando} onClick={aoContar}>
        {criando
          ? "Enviando…"
          : quantos === 0
            ? "Contar antes de importar"
            : `Contar antes de importar (${contarEspacos(quantos)})`}
      </Button>
    </div>
  );
}

function Caixas({
  itens,
  marcados,
  aoMarcar,
}: Pick<MarcacaoProps, "itens" | "marcados" | "aoMarcar">) {
  const alternar = (id: string) =>
    aoMarcar(marcados.includes(id) ? marcados.filter((m) => m !== id) : [...marcados, id]);
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-1 text-[13px] font-medium">Espaços para importar</legend>
      <div className="flex gap-2">
        <Button
          variante="contorno"
          tamanho="compacto"
          onClick={() => aoMarcar(itens.map((e) => e.id))}
        >
          Todos
        </Button>
        <Button variante="contorno" tamanho="compacto" onClick={() => aoMarcar([])}>
          Nenhum
        </Button>
      </div>
      {itens.map((e) => (
        <label key={e.id} className="flex min-h-8 items-center gap-2 text-[13px]">
          <input
            type="checkbox"
            checked={marcados.includes(e.id)}
            onChange={() => alternar(e.id)}
          />
          <span className="min-w-0 flex-1 break-words">{e.nome}</span>
          {e.privado && <span className="text-muted-foreground">privado</span>}
        </label>
      ))}
    </fieldset>
  );
}

function Aviso() {
  return (
    <div className="flex flex-col gap-1 text-[13px] text-muted-foreground">
      <p>
        O espaço entra fechado: só gestores e quem já tinha acesso no ClickUp com o mesmo e-mail
        aqui. Convidados do ClickUp ficam de fora: adicione-os nos membros do espaço depois.
      </p>
      <p>
        Pasta, lista ou tarefa privada no ClickUp não entra: aparece na contagem como bloqueada.
      </p>
      <p>Nada muda no ClickUp.</p>
      <p>Primeiro o sistema só conta. No NM, nada é gravado até você confirmar.</p>
    </div>
  );
}
