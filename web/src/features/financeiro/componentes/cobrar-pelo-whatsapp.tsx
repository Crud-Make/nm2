import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, Esqueleto } from "@/ui/estado";

import { useCobranca, useCobrar } from "../api/cobranca";
import { mensagemDoErro } from "../api/honorarios";

const FALHA = "Não foi possível enviar pelo WhatsApp. Tente de novo.";

type Props = { parcelaId: string; nome: string; aoFechar: () => void };

type Dados = { texto: string; pixCadastrado: boolean; contatoBloqueado: boolean };

function Avisos({ pixCadastrado, contatoBloqueado }: Omit<Dados, "texto">) {
  return (
    <>
      {contatoBloqueado ? (
        <p role="alert" className="text-sm text-destructive">
          Este contato pediu para não receber mensagens. A cobrança não pode ser enviada.
        </p>
      ) : null}
      {!pixCadastrado ? (
        <p className="text-xs text-muted-foreground">
          O PIX do escritório ainda não foi cadastrado, então a mensagem vai sem a chave.
        </p>
      ) : null}
    </>
  );
}

function Texto(p: { id: string; valor: string; pronto: string; mudar: (t: string) => void }) {
  return (
    <>
      <div className="flex items-center justify-between gap-2">
        <label htmlFor={p.id} className="text-xs text-muted-foreground">
          Mensagem (pode editar antes de enviar)
        </label>
        <button type="button" className="text-xs underline" onClick={() => p.mudar(p.pronto)}>
          Voltar ao texto pronto
        </button>
      </div>
      <textarea
        id={p.id}
        value={p.valor}
        maxLength={4096}
        onChange={(e) => p.mudar(e.target.value)}
        className="min-h-40 rounded-md border bg-background p-2 text-sm leading-relaxed"
      />
    </>
  );
}

// a chave de idempotência só muda depois de uma falha, para o reenvio não duplicar
function useEnvio(parcelaId: string) {
  const cobrar = useCobrar(parcelaId);
  const [chave, setChave] = useState(() => crypto.randomUUID());
  const [erro, setErro] = useState<string>();
  const [enviada, setEnviada] = useState(false);
  const enviar = (texto: string) => {
    setErro(undefined);
    cobrar.mutate(
      { texto: texto.trim(), chaveIdempotencia: chave },
      {
        onSuccess: () => setEnviada(true),
        onError: (falha) => {
          setErro(mensagemDoErro(falha, FALHA));
          setChave(crypto.randomUUID());
        },
      },
    );
  };
  return { enviar, erro, enviada, enviando: cobrar.isPending };
}

// o texto vem pronto e editável; nada sai sem alguém apertar Enviar (spec 038, item 28)
function Editor({ dados, ...p }: Props & { dados: Dados }) {
  const [texto, setTexto] = useState(dados.texto);
  const envio = useEnvio(p.parcelaId);
  if (envio.enviada) {
    return (
      <p role="status" className="text-sm">
        Cobrança enviada para {p.nome}.{" "}
        <button type="button" className="underline" onClick={p.aoFechar}>
          Fechar
        </button>
      </p>
    );
  }
  return (
    <div className="flex flex-col gap-2">
      <Avisos pixCadastrado={dados.pixCadastrado} contatoBloqueado={dados.contatoBloqueado} />
      <Texto id={`cobranca-${p.parcelaId}`} valor={texto} pronto={dados.texto} mudar={setTexto} />
      {envio.erro !== undefined ? (
        <p role="alert" className="text-sm text-destructive">
          {envio.erro}
        </p>
      ) : null}
      <div className="flex justify-end gap-2">
        <Button variante="fantasma" className="h-8" onClick={p.aoFechar}>
          Cancelar
        </Button>
        <Button
          className="h-8"
          disabled={envio.enviando || dados.contatoBloqueado || texto.trim() === ""}
          onClick={() => envio.enviar(texto)}
        >
          {envio.enviando ? "Enviando..." : "Enviar pelo WhatsApp"}
        </Button>
      </div>
    </div>
  );
}

export function CobrarPeloWhatsApp(p: Props) {
  const consulta = useCobranca(p.parcelaId);
  return (
    <section aria-label={`Cobrar ${p.nome}`} className="rounded-md border p-3">
      {consulta.isPending ? (
        <Carregando rotulo="Montando a cobrança">
          <Esqueleto className="h-40 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <p role="alert" className="text-sm text-destructive">
          Não deu para montar a cobrança.{" "}
          <button type="button" className="underline" onClick={() => void consulta.refetch()}>
            Tentar de novo
          </button>
        </p>
      ) : (
        <Editor {...p} dados={consulta.data} />
      )}
    </section>
  );
}
