import { useState } from "react";

import { Button } from "@/ui/button";

import { useCriarTarefas, type Analise } from "../api/reunioes";

interface Props {
  contatoId: string;
  reuniaoId: string;
  analise: Analise;
}

export function Resultado({ contatoId, reuniaoId, analise }: Props) {
  return (
    <div className="space-y-4 text-sm">
      <p>{analise.resumo}</p>
      <Qualificacao q={analise.qualificacao} />
      <Lista titulo="Pontos fortes" itens={analise.pontosFortes} />
      <Lista titulo="Objeções" itens={analise.objecoes} />
      <Lista titulo="Próximos passos" itens={analise.proximosPassos} />
      <Tarefas contatoId={contatoId} reuniaoId={reuniaoId} tarefas={analise.tarefasSugeridas} />
    </div>
  );
}

// BANT do NM ONE (SalesAnalysisResult.tsx); só o que o cliente disse
function Qualificacao({ q }: { q?: Analise["qualificacao"] }) {
  if (q === undefined) return null;
  const linhas: [string, string | undefined][] = [
    ["Orçamento", q.orcamento],
    ["Quem decide", q.decisor],
    ["Necessidade", q.necessidade],
    ["Prazo", q.prazo],
  ];
  return (
    <section>
      <h3 className="mb-1 font-medium">Qualificação</h3>
      <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1">
        {linhas.map(([rotulo, valor]) => (
          <div key={rotulo} className="contents">
            <dt className="text-muted-foreground">{rotulo}</dt>
            <dd>{valor ?? "não foi dito"}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}

function Lista({ titulo, itens }: { titulo: string; itens: string[] }) {
  if (itens.length === 0) return null;
  return (
    <section>
      <h3 className="mb-1 font-medium">{titulo}</h3>
      <ul className="list-disc space-y-1 pl-5">
        {itens.map((item, i) => (
          <li key={i}>{item}</li>
        ))}
      </ul>
    </section>
  );
}

function Tarefas({
  contatoId,
  reuniaoId,
  tarefas,
}: {
  contatoId: string;
  reuniaoId: string;
  tarefas: Analise["tarefasSugeridas"];
}) {
  const criar = useCriarTarefas(contatoId, reuniaoId);
  const pendentes = tarefas.flatMap((t, i) => (t.aceita ? [] : [i]));
  const [marcadas, setMarcadas] = useState<number[]>(pendentes);
  if (tarefas.length === 0) return null;
  const alternar = (i: number) =>
    setMarcadas((m) => (m.includes(i) ? m.filter((x) => x !== i) : [...m, i]));
  return (
    <section>
      <h3 className="mb-1 font-medium">Tarefas sugeridas</h3>
      <ul className="space-y-1">
        {tarefas.map((t, i) => (
          <li key={i}>
            <label className="flex items-start gap-2">
              <input
                type="checkbox"
                className="mt-1"
                disabled={t.aceita}
                checked={t.aceita || marcadas.includes(i)}
                onChange={() => alternar(i)}
              />
              <span>
                {t.titulo}
                {t.prazo !== undefined && (
                  <span className="text-muted-foreground">
                    {" "}
                    até {new Date(`${t.prazo}T12:00`).toLocaleDateString("pt-BR")}
                  </span>
                )}
                {t.aceita && <span className="text-muted-foreground"> (criada)</span>}
              </span>
            </label>
          </li>
        ))}
      </ul>
      {pendentes.length > 0 && (
        <Button
          className="mt-2"
          disabled={criar.isPending || marcadas.length === 0}
          onClick={() => criar.mutate(marcadas.filter((i) => pendentes.includes(i)))}
        >
          {criar.isPending ? "Criando..." : "Criar tarefas"}
        </Button>
      )}
      {criar.isError && (
        <p role="alert" className="mt-1 text-destructive">
          Não foi possível criar as tarefas. Tente de novo.
        </p>
      )}
    </section>
  );
}
