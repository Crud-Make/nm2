import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { EmailsDeMovimentacao } from "@/features/emails-de-movimentacao";
import {
  DetalheDaMovimentacao,
  HistoricoDeCiencia,
  ListaDeMovimentacoes,
  MovimentacoesPorAdvogado,
} from "@/features/movimentacoes";
import { TelaDeProcessos, type BuscaDeProcessos } from "@/features/processos";

export function PaginaDeProcessos(p: {
  busca: BuscaDeProcessos;
  aoNavegar: (busca: BuscaDeProcessos) => void;
}) {
  const navegar = useNavigate();
  return (
    <TelaDeProcessos
      busca={p.busca}
      aoNavegar={p.aoNavegar}
      movimentacoes={
        <MovimentacoesDaAba busca={p.busca} aoNavegar={p.aoNavegar} />
      }
      aoManifestar={(origem) =>
        void navegar({ to: "/producao-juridica", search: origem })
      }
    />
  );
}

function MovimentacoesDaAba(p: {
  busca: BuscaDeProcessos;
  aoNavegar: (busca: BuscaDeProcessos) => void;
}) {
  const navegar = useNavigate();
  const [visao, setVisao] = useState<"advogado" | "historico" | "todas" | "emails">(
    "advogado",
  );
  const abrir = (id: string) => p.aoNavegar({ ...p.busca, movimentacao: id });
  return (
    <div className="space-y-3">
      <div role="tablist" className="flex gap-1 text-sm">
        {(
          [
            ["advogado", "Por advogado"],
            ["historico", "Histórico"],
            ["todas", "Todas"],
            ["emails", "E-mails"],
          ] as const
        ).map(([valor, rotulo]) => (
          <button
            key={valor}
            type="button"
            role="tab"
            aria-selected={visao === valor}
            onClick={() => setVisao(valor)}
            className="rounded-lg px-3 py-1.5 hover:bg-pairar aria-selected:bg-pairar aria-selected:font-medium"
          >
            {rotulo}
          </button>
        ))}
      </div>
      {visao === "advogado" && (
        <MovimentacoesPorAdvogado
          aberta={p.busca.movimentacao}
          aoAbrir={abrir}
        />
      )}
      {visao === "historico" && (
        <HistoricoDeCiencia aberta={p.busca.movimentacao} aoAbrir={abrir} />
      )}
      {visao === "emails" && <EmailsDeMovimentacao />}
      {visao !== "todas" && visao !== "emails" && p.busca.movimentacao !== undefined && (
        <div className="h-[32rem] overflow-hidden rounded-xl border">
          <DetalheDaMovimentacao
            id={p.busca.movimentacao}
            aoFazerPeca={(peca) =>
              void navegar({ to: "/producao-juridica", search: peca })
            }
          />
        </div>
      )}
      {visao === "todas" && (
        <div className="grid h-[32rem] overflow-hidden rounded-xl border md:grid-cols-[22rem_1fr]">
          <ListaDeMovimentacoes
            semCliente={p.busca.semCliente === 1}
            leitura={p.busca.leitura}
            prazo={p.busca.prazo}
            aberta={p.busca.movimentacao}
            aoMudar={({ semCliente, aberta }) =>
              p.aoNavegar({
                ...p.busca,
                semCliente:
                  semCliente === undefined
                    ? p.busca.semCliente
                    : semCliente
                      ? 1
                      : undefined,
                movimentacao: aberta,
              })
            }
          />
          <DetalheDaMovimentacao
            id={p.busca.movimentacao}
            aoFazerPeca={(peca) =>
              void navegar({ to: "/producao-juridica", search: peca })
            }
          />
        </div>
      )}
    </div>
  );
}
