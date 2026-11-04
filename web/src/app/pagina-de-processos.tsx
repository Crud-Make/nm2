import { useNavigate } from "@tanstack/react-router";

import { DetalheDaMovimentacao, ListaDeMovimentacoes } from "@/features/movimentacoes";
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
      movimentacoes={<MovimentacoesDaAba busca={p.busca} aoNavegar={p.aoNavegar} />}
      aoManifestar={(origem) => void navegar({ to: "/producao-juridica", search: origem })}
    />
  );
}

function MovimentacoesDaAba(p: {
  busca: BuscaDeProcessos;
  aoNavegar: (busca: BuscaDeProcessos) => void;
}) {
  const navegar = useNavigate();
  return (
    <div className="grid h-[32rem] overflow-hidden rounded-xl border md:grid-cols-[22rem_1fr]">
      <ListaDeMovimentacoes
        semCliente={p.busca.semCliente === 1}
        leitura={p.busca.leitura}
        prazo={p.busca.prazo}
        aberta={p.busca.movimentacao}
        aoMudar={({ semCliente, aberta }) =>
          p.aoNavegar({
            ...p.busca,
            semCliente: semCliente === undefined ? p.busca.semCliente : semCliente ? 1 : undefined,
            movimentacao: aberta,
          })
        }
      />
      <DetalheDaMovimentacao
        id={p.busca.movimentacao}
        aoFazerPeca={(peca) => void navegar({ to: "/producao-juridica", search: peca })}
      />
    </div>
  );
}
