import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { AvisoDeFalha, EstadoErro, Esqueleto } from "@/ui/estado";

import { useAnalisar, useCriarReuniao, useReunioes, type Reuniao } from "../api/reunioes";
import { Janela } from "./janela";
import { Resultado } from "./resultado";
import { Transcricao } from "./transcricao";

// botão no cabeçalho da conversa (no NM ONE fica no LeadSmartHeader do WhatsApp)
export function ReuniaoDeVenda({ contatoId }: { contatoId: string }) {
  const [aberta, setAberta] = useState(false);
  return (
    <>
      <Button variante="contorno" className="h-8" onClick={() => setAberta(true)}>
        Reunião de venda
      </Button>
      {aberta && (
        <Janela titulo="Reunião de venda" aoFechar={() => setAberta(false)} lateral>
          <Reunioes contatoId={contatoId} />
        </Janela>
      )}
    </>
  );
}

// também é a aba Reuniões da ficha do lead (o app passa ao funil)
export function Reunioes({ contatoId }: { contatoId: string }) {
  const lista = useReunioes(contatoId);
  const criar = useCriarReuniao(contatoId);
  const [escolhida, setEscolhida] = useState<string>();
  if (lista.isPending) return <Esqueleto className="h-32 w-full" />;
  if (lista.isLoadingError)
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as reuniões."
        aoTentar={() => void lista.refetch()}
      />
    );
  const atual = lista.data.find((r) => r.id === escolhida) ?? lista.data[0];
  return (
    <div className="space-y-4">
      <AvisoDeFalha consulta={lista} />
      <div className="flex flex-wrap items-center gap-2">
        {lista.data.length > 1 && (
          <select
            aria-label="Reunião"
            value={atual?.id}
            onChange={(e) => setEscolhida(e.target.value)}
            className="h-8 rounded-lg border border-input bg-card px-2 text-sm"
          >
            {lista.data.map((r) => (
              <option key={r.id} value={r.id}>
                {new Date(r.criadoEm).toLocaleString("pt-BR")}
              </option>
            ))}
          </select>
        )}
        <Button
          variante={atual === undefined ? "padrao" : "contorno"}
          className="h-8"
          disabled={criar.isPending}
          onClick={() => criar.mutate(undefined, { onSuccess: (r) => setEscolhida(r.id) })}
        >
          {criar.isPending ? "Criando..." : "Nova reunião"}
        </Button>
      </div>
      {criar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível criar a reunião. Tente de novo.
        </p>
      )}
      {atual === undefined ? (
        <p className="text-sm text-muted-foreground">
          Nenhuma reunião de venda com este contato. Crie uma, faça a chamada no Meet e cole a
          transcrição para a IA analisar.
        </p>
      ) : (
        <Detalhe key={atual.id} contatoId={contatoId} reuniao={atual} />
      )}
    </div>
  );
}

function falha(erro: unknown): string {
  if (ehStatus(erro, 503)) return "A IA está fora do ar agora. Tente em alguns minutos.";
  return "Não foi possível gerar a análise. Tente de novo.";
}

function Detalhe({ contatoId, reuniao }: { contatoId: string; reuniao: Reuniao }) {
  const analisar = useAnalisar(contatoId, reuniao.id);
  const [refazer, setRefazer] = useState(false);
  if (reuniao.analise !== undefined && !refazer)
    return (
      <div className="space-y-3">
        <Resultado contatoId={contatoId} reuniaoId={reuniao.id} analise={reuniao.analise} />
        <Button variante="fantasma" onClick={() => setRefazer(true)}>
          Trocar a transcrição
        </Button>
      </div>
    );
  return (
    <div className="space-y-3">
      <a
        href={reuniao.linkReuniao ?? "https://meet.google.com/new"}
        target="_blank"
        rel="noreferrer"
        className="text-sm underline"
      >
        Abrir o Google Meet em outra aba
      </a>
      <Transcricao
        contatoId={contatoId}
        reuniaoId={reuniao.id}
        enviando={analisar.isPending}
        erro={analisar.isError ? falha(analisar.error) : undefined}
        aoEnviar={(t) => analisar.mutate(t, { onSuccess: () => setRefazer(false) })}
      />
    </div>
  );
}
