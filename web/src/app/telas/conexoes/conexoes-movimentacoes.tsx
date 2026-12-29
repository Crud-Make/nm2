import { DetalheDaMovimentacao, ListaDeMovimentacoes } from "@/features/movimentacoes";

import type { BuscaDeConexoes } from "../../busca-de-conexoes";

export function MovimentacoesDeConexoes({
  busca,
  mudar,
}: {
  busca: BuscaDeConexoes;
  mudar: (mudanca: Partial<BuscaDeConexoes>) => void;
}) {
  return (
    <div className="grid h-[32rem] overflow-hidden rounded-xl border md:grid-cols-[22rem_1fr]">
      <ListaDeMovimentacoes
        semCliente={busca.semCliente === 1}
        aberta={busca.movimentacao}
        aoMudar={({ semCliente, aberta }) =>
          mudar({
            ...(semCliente === undefined
              ? {}
              : { semCliente: semCliente ? 1 : undefined }),
            ...(aberta === undefined ? {} : { movimentacao: aberta }),
          })
        }
      />
      <DetalheDaMovimentacao id={busca.movimentacao} />
    </div>
  );
}
