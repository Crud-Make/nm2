import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useVersoes, type ChaveDoAgente, type VersaoAgente } from "../api/agentes";
import { formatarDataHora } from "../formatacao";

export const STATUS_DA_VERSAO: Record<VersaoAgente["status"], string> = {
  rascunho: "Rascunho",
  publicada: "Atende agora",
  superada: "Substituída",
};

export function autoria(versao: VersaoAgente): string {
  if (versao.publicadaEm !== undefined) {
    const quem = versao.publicadaPor === undefined ? "pelo sistema" : `por ${versao.publicadaPor}`;
    return `Publicada em ${formatarDataHora(versao.publicadaEm)} ${quem}`;
  }
  const quem = versao.criadaPor === undefined ? "pelo sistema" : `por ${versao.criadaPor}`;
  return `Criada em ${formatarDataHora(versao.criadaEm)} ${quem}`;
}

export function TextoDaVersao({ versao }: { versao: VersaoAgente }) {
  return (
    <div className="space-y-2 rounded-lg bg-muted p-3">
      <p className="max-h-72 overflow-y-auto text-sm whitespace-pre-wrap">{versao.instrucoes}</p>
      {versao.palavras.length > 0 && (
        <p className="text-xs text-muted-foreground">
          Palavras do escritório: {versao.palavras.join(", ")}
        </p>
      )}
    </div>
  );
}

// o texto de uma versão (spec 024, cenário 9); lê o mesmo histórico da tela, até 50 versões
export function VersaoDasInstrucoes({ papel, numero }: { papel: ChaveDoAgente; numero: number }) {
  const consulta = useVersoes(papel, true);
  if (consulta.isPending) {
    return (
      <Carregando rotulo={`Lendo a versão ${numero}`}>
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem={`Não foi possível ler a versão ${numero} das instruções.`}
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const versao = consulta.data.find((v) => v.numero === numero);
  if (versao === undefined) {
    return (
      <p className="text-sm text-muted-foreground">
        A versão {numero} não está entre as 50 mais novas do histórico, por isso o texto dela não
        aparece aqui.
      </p>
    );
  }
  return (
    <section aria-label={`Versão ${numero} das instruções`} className="space-y-2">
      <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <span className="text-sm font-medium tabular-nums">Versão {versao.numero}</span>
        <span className="text-xs text-muted-foreground">{STATUS_DA_VERSAO[versao.status]}</span>
        <span className="text-xs text-muted-foreground tabular-nums">{autoria(versao)}</span>
      </div>
      <TextoDaVersao versao={versao} />
    </section>
  );
}
