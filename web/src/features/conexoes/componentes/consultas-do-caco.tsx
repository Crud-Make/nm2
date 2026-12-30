import { useState } from "react";

import { Button } from "@/ui/button";

import { useConsultasDoCaco, type ConsultaAgenteInterno } from "../api/drive-acervo";
import { dataEHora } from "../formatacao";

const RESULTADO = { ok: "Ok", erro: "Erro", recusada: "Recusada", negada: "Negada" } as const;
const MOTIVO = {
  sem_acesso: "Sem acesso",
  nivel_bloqueado: "Nível bloqueado",
  instrucao_em_conteudo: "Instrução no conteúdo",
  suspenso: "Caco suspenso",
} as const;
const ALVO = {
  cliente: { rotulo: "Cliente", rota: "/controladoria/" },
  processo: { rotulo: "Processo", rota: "/processos?aberto=" },
  tarefa: { rotulo: "Tarefa", rota: "/clicknm/tarefas/" },
} as const;
const UUID = /^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$/i;
// três algarismos: a consulta a leis leva milésimos, e com uma casa viraria "0 s"
const SEGUNDOS = new Intl.NumberFormat("pt-BR", { maximumSignificantDigits: 3 });

// spec 089, item 7: o que o Caco de fato executou, sem a pergunta
export function ConsultasDoCaco() {
  const [soNegadas, setSoNegadas] = useState(false);
  const q = useConsultasDoCaco(soNegadas);
  return (
    <div className="space-y-2 text-sm">
      <div className="flex items-center justify-between gap-4">
        <p className="text-muted-foreground">
          Últimas 100 ferramentas que o Caco executou, da mais recente.
        </p>
        <label className="flex items-center gap-2 whitespace-nowrap">
          <input
            type="checkbox"
            checked={soNegadas}
            onChange={(e) => setSoNegadas(e.target.checked)}
          />
          Negadas
        </label>
        <Button
          variante="contorno"
          className="h-8"
          disabled={q.isFetching}
          onClick={() => void q.refetch()}
        >
          Atualizar consultas
        </Button>
      </div>
      {q.isPending && (
        <p role="status" className="text-muted-foreground">
          Lendo as consultas…
        </p>
      )}
      {q.isError && (
        <p role="alert" className="text-atencao">
          Não foi possível ler as consultas.
        </p>
      )}
      {q.data?.length === 0 && (
        <p>{soNegadas ? "Nenhuma tentativa negada." : "O Caco ainda não consultou nada."}</p>
      )}
      {q.data !== undefined && q.data.length > 0 && <Tabela itens={q.data} />}
    </div>
  );
}

function Fontes({ fontes }: { fontes: string[] }) {
  if (fontes.length === 0) return <>—</>;
  const resto = fontes.length - 3;
  return (
    <span title={fontes.join("\n")}>
      {fontes.slice(0, 3).join(", ")}
      {resto > 0 && <span className="text-muted-foreground"> +{resto}</span>}
    </span>
  );
}

// spec 116, item 13: de quem foi a leitura, só pelo ID; a tarefa que só está no ClickUp vem com o ID de lá e abre lá
function DeQuem({ alvo }: { alvo: ConsultaAgenteInterno["alvo"] }) {
  if (alvo === undefined) return <>—</>;
  const { rotulo, rota } = ALVO[alvo.tipo];
  const noClickUp = alvo.tipo === "tarefa" && !UUID.test(alvo.id);
  return (
    <a
      href={(noClickUp ? "https://app.clickup.com/t/" : rota) + alvo.id}
      target={noClickUp ? "_blank" : undefined}
      rel="noreferrer"
      className="text-canal-acento hover:underline"
    >
      {rotulo}
    </a>
  );
}

function Tabela({ itens }: { itens: ConsultaAgenteInterno[] }) {
  return (
    <div className="max-h-80 overflow-auto">
      <table className="w-full text-sm">
        <caption className="sr-only">Consultas do Caco</caption>
        <thead>
          <tr className="border-b text-left text-muted-foreground">
            <th className="py-1 pr-4 font-medium">Quando</th>
            <th className="py-1 pr-4 font-medium">Quem</th>
            <th className="py-1 pr-4 font-medium">Ferramenta</th>
            <th className="py-1 pr-4 font-medium">De quem</th>
            <th className="py-1 pr-4 font-medium">Resultado</th>
            <th className="py-1 pr-4 font-medium">Motivo</th>
            <th className="py-1 pr-4 text-right font-medium">Itens</th>
            <th className="py-1 pr-4 text-right font-medium">Tempo</th>
            <th className="py-1 pr-4 font-medium">Fontes</th>
            <th className="py-1 font-medium">Enviado (tribunal ou leis)</th>
          </tr>
        </thead>
        <tbody>
          {itens.map((c, i) => (
            <tr key={`${c.criadaEm}-${i}`} className="border-b align-top last:border-0">
              <td className="py-1 pr-4 whitespace-nowrap tabular-nums">{dataEHora(c.criadaEm)}</td>
              <td className="py-1 pr-4">{c.usuario ?? "—"}</td>
              <td className="py-1 pr-4 font-mono text-xs">{c.ferramenta}</td>
              <td className="py-1 pr-4">
                <DeQuem alvo={c.alvo} />
              </td>
              <td className={`py-1 pr-4 ${c.resultado === "ok" ? "" : "text-atencao"}`}>
                {RESULTADO[c.resultado]}
              </td>
              <td className="py-1 pr-4">{c.motivo ? MOTIVO[c.motivo] : "—"}</td>
              <td className="py-1 pr-4 text-right tabular-nums">
                {c.itens.toLocaleString("pt-BR")}
              </td>
              <td className="py-1 pr-4 text-right whitespace-nowrap tabular-nums">
                {c.durMs ? `${SEGUNDOS.format(c.durMs / 1000)} s` : "—"}
              </td>
              <td className="py-1 pr-4">
                <Fontes fontes={c.fontes} />
              </td>
              <td className="py-1">{c.enviado ?? "—"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
