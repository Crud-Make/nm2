import { useRef, useState } from "react";

import type { Canal } from "@/api/tipos";

import { sobraDoTexto } from "../../regras/limites";
import type { Enviar } from "../conversa/use-envio-da-conversa";
import { BotaoDaCaixa } from "./botao-da-caixa";
import { CampoDeTexto, type Selecao } from "./campo-de-texto";
import { AvisoDoMicrofone, BarraDoGravador } from "./gravador";
import { IconeEnviar, IconeMicrofone } from "./icones";
import { MenuDoClipe } from "./menu-do-clipe";
import { SeletorDeEmoji } from "./seletor-de-emoji";
import { useGravador } from "./use-gravador";

interface Props {
  canal: Canal;
  enviar: Enviar;
  escolherArquivo: (arquivo: File) => void;
}

// o emoji entra onde estava o cursor, mesmo que o foco tenha ido para o seletor
function useTexto() {
  const [texto, setTexto] = useState("");
  const [cursor, setCursor] = useState<{ posicao: number } | null>(null);
  const selecao = useRef<Selecao>({ inicio: 0, fim: 0 });
  function inserir(trecho: string) {
    const inicio = Math.min(selecao.current.inicio, texto.length);
    const fim = Math.min(selecao.current.fim, texto.length);
    const posicao = inicio + trecho.length;
    setTexto(texto.slice(0, inicio) + trecho + texto.slice(fim));
    selecao.current = { inicio: posicao, fim: posicao };
    setCursor({ posicao });
  }
  const aoSelecionar = (nova: Selecao) => {
    selecao.current = nova;
  };
  return { texto, setTexto, cursor, aoSelecionar, inserir };
}

// a caixa de mensagem do WhatsApp: emoji, clipe, campo e microfone que vira enviar (spec 005)
export function CaixaDeMensagem({ canal, enviar, escolherArquivo }: Props) {
  const { texto, setTexto, cursor, aoSelecionar, inserir } = useTexto();
  const gravador = useGravador((arquivo) => enviar({ tipo: "midia", arquivo, voz: true }));
  const sobra = sobraDoTexto(canal, texto);
  const mandar = () => {
    if (texto.trim() === "" || sobra < 0) return;
    enviar({ tipo: "texto", texto: texto.trim() });
    setTexto("");
  };
  const { fase } = gravador.estado;
  if (fase === "sem-permissao") {
    return <AvisoDoMicrofone aoFechar={() => gravador.setEstado({ fase: "parado" })} />;
  }
  if (fase === "gravando" || fase === "previa") return <BarraDoGravador gravador={gravador} />;
  return (
    <div className="flex flex-1 items-end gap-1">
      <SeletorDeEmoji aoEscolher={inserir} />
      <MenuDoClipe canal={canal} aoEscolher={escolherArquivo} />
      <CampoDeTexto
        texto={texto}
        cursor={cursor}
        aoMudar={setTexto}
        aoSelecionar={aoSelecionar}
        aoEnviar={mandar}
      />
      {texto.trim() === "" ? (
        <BotaoDaCaixa
          rotulo="Gravar áudio"
          disabled={fase === "pedindo"}
          onClick={() => void gravador.comecar()}
        >
          <IconeMicrofone />
        </BotaoDaCaixa>
      ) : (
        <BotaoEnviar sobra={sobra} aoEnviar={mandar} />
      )}
    </div>
  );
}

// passou do limite do canal: o enviar desativa e mostra quanto passou (cenário 3)
function BotaoEnviar({ sobra, aoEnviar }: { sobra: number; aoEnviar: () => void }) {
  return (
    <>
      {sobra < 0 && (
        <span
          role="status"
          aria-label={`${-sobra} acima do limite`}
          className="self-center px-1 text-xs font-medium text-destructive tabular-nums"
        >
          {sobra}
        </span>
      )}
      <BotaoDaCaixa rotulo="Enviar" disabled={sobra < 0} onClick={aoEnviar}>
        <IconeEnviar />
      </BotaoDaCaixa>
    </>
  );
}
