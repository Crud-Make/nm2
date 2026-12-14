import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useHonorariosDaPasta, type Honorario } from "../api/abas";
import { dataSemHora, reais } from "./formatos";

const FORMA: Record<Honorario["forma"], string> = {
  avista: "À vista",
  parcelado: "Parcelado",
  exito: "Êxito",
};
const SITUACAO: Record<Honorario["situacao"], string> = {
  ativo: "Ativo",
  quitado: "Quitado",
  cancelado: "Cancelado",
};

// honorários dos contatos da pasta pela API da 038 (spec 038:246-247)
export function AbaFinanceiro({ pastaId }: { pastaId: string }) {
  const honorarios = useHonorariosDaPasta(pastaId);
  if (honorarios.isPending) {
    return (
      <Carregando rotulo="Carregando honorários">
        <Esqueleto className="h-24" />
      </Carregando>
    );
  }
  if (honorarios.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os honorários. Confira a conexão e tente de novo."
        aoTentar={() => void honorarios.refetch()}
      />
    );
  }
  if (honorarios.data.itens.length === 0) {
    return <EstadoVazio titulo="Nenhum honorário nesta pasta" />;
  }
  return (
    <ul className="divide-y rounded-md border">
      {honorarios.data.itens.map((h) => (
        <LinhaDoHonorario key={h.id} honorario={h} />
      ))}
    </ul>
  );
}

function LinhaDoHonorario({ honorario: h }: { honorario: Honorario }) {
  const abertas = h.parcelas.filter((p) => p.situacao === "aberta");
  const vencidas = abertas.filter((p) => p.vencida).length;
  const proxima = abertas[0];
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-1 px-4 py-2.5 text-sm">
      <span className="min-w-0 flex-1 truncate font-medium">{h.descricao}</span>
      <span className="text-xs text-muted-foreground">
        {FORMA[h.forma]} · {SITUACAO[h.situacao]}
      </span>
      {vencidas > 0 ? (
        <span className="text-xs font-medium text-destructive">
          {vencidas === 1
            ? "1 parcela vencida"
            : `${vencidas} parcelas vencidas`}
        </span>
      ) : (
        proxima !== undefined && (
          <span className="text-xs text-muted-foreground">
            Próxima {dataSemHora(proxima.vencimento)}
          </span>
        )
      )}
      <span className="w-28 shrink-0 text-right font-medium tabular-nums">
        {reais(h.valorTotalCentavos)}
      </span>
    </li>
  );
}
