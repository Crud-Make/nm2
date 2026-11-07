import type { ReactNode } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { EsperarParaGerar, useGerarResumo, useResumo, type CardPainel } from "../../api/paineis";
import { formatarData } from "../../datas";
import { mensagemDoErro } from "../erro-perto";
import { Moldura } from "./moldura";

interface Props {
  card: CardPainel;
  visId: string;
  edicao?: ReactNode;
}

// 429: espera o Retry-After; 503: sem IA configurada ou ela falhou
function mensagemDoGerar(erro: Error | null) {
  if (erro === null) return undefined;
  if (erro instanceof EsperarParaGerar) {
    return `Gere de novo em ${Math.max(1, Math.ceil(erro.segundos / 60))} min`;
  }
  if (erro instanceof ErroDaApi && erro.status === 503) return "Resumo indisponível";
  return mensagemDoErro(erro);
}

export function CardResumo({ card, visId, edicao }: Props) {
  const resumo = useResumo(visId);
  const gerar = useGerarResumo(visId);
  const aviso = mensagemDoGerar(gerar.error);
  return (
    <Moldura
      card={card}
      edicao={edicao}
      atualizar={{ aoAtualizar: () => void resumo.refetch(), atualizando: resumo.isFetching }}
    >
      <div className="flex h-full flex-col gap-2">
        <Texto titulo={card.titulo} resumo={resumo} />
        <div className="mt-auto flex flex-wrap items-center gap-2">
          <Button
            variante="contorno"
            className="h-8"
            disabled={gerar.isPending}
            onClick={() => gerar.mutate()}
          >
            {gerar.isPending ? "Gerando resumo…" : "Gerar resumo"}
          </Button>
          {aviso !== undefined && (
            <p role="alert" className="text-xs text-texto-2">
              {aviso}
            </p>
          )}
        </div>
      </div>
    </Moldura>
  );
}

function Texto({ titulo, resumo }: { titulo: string; resumo: ReturnType<typeof useResumo> }) {
  if (resumo.isPending) {
    return (
      <Carregando rotulo={`Carregando ${titulo}`}>
        <Esqueleto className="h-16 w-full" />
      </Carregando>
    );
  }
  if (resumo.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar o resumo."
        aoTentar={() => void resumo.refetch()}
      />
    );
  }
  if (resumo.data === null) return <EstadoVazio titulo="Ainda sem resumo" />;
  return (
    <>
      <p className="text-[13px] whitespace-pre-line text-texto-2">{resumo.data.texto}</p>
      <p className="text-xs text-muted-foreground tabular-nums">
        Gerado em {formatarData(resumo.data.geradoEm, true)}
        {resumo.data.geradoPor && ` por ${resumo.data.geradoPor.nome}`}
      </p>
    </>
  );
}
