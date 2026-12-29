import { useRef, useState } from "react";

import type { Canal } from "@/api/tipos";

import type { RespostaRapida } from "../../api/respostas-rapidas";
import { sobraDoTexto } from "../../regras/limites";
import { temVariavelDeNome, trocarVariaveis } from "../../regras/resposta-rapida";
import type { Enviar } from "../conversa/use-envio-da-conversa";
import { BotaoDaCaixa } from "./botao-da-caixa";
import { CampoDeTexto, type Selecao } from "./campo-de-texto";
import { AvisoDoMicrofone, BarraDoGravador } from "./gravador";
import { IconeEnviar, IconeMicrofone } from "./icones";
import { MenuDeRespostasRapidas } from "./menu-de-respostas";
import { MenuDoClipe } from "./menu-do-clipe";
import { SeletorDeEmoji } from "./seletor-de-emoji";
import { useGravador } from "./use-gravador";
import { useMenuDeRespostas } from "./use-menu-de-respostas";
import { useRascunho } from "./use-rascunho";

interface Props {
  // o rascunho é de uma pessoa numa conversa: fechar e reabrir traz o texto de volta
  euId: string;
  conversaId: string;
  canal: Canal;
  // nome que pode ir ao cliente; undefined quando o contato não tem nome (spec 059, regra 7)
  nome: string | undefined;
  enviar: Enviar;
  escolherArquivo: (arquivo: File) => void;
}

// o emoji entra onde estava o cursor, mesmo que o foco tenha ido para o seletor
function useTexto(euId: string, conversaId: string) {
  const [texto, setTexto] = useRascunho(euId, conversaId);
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
  // a resposta rápida troca o campo inteiro e o cursor vai ao fim (spec 059, regra 2)
  function substituir(novo: string) {
    setTexto(novo);
    selecao.current = { inicio: novo.length, fim: novo.length };
    setCursor({ posicao: novo.length });
  }
  return { texto, setTexto, cursor, aoSelecionar, inserir, substituir };
}

// escolher não envia: o texto entra no campo para a pessoa revisar; sem nome, o literal fica e avisa (regra 8)
function useRespostaRapida(
  texto: string,
  nome: string | undefined,
  substituir: (texto: string) => void,
) {
  const [faltouNome, setFaltouNome] = useState(false);
  const escolher = (resposta: RespostaRapida) => {
    const trocado = trocarVariaveis(resposta.texto, nome);
    setFaltouNome(trocado.faltouNome);
    substituir(trocado.texto);
  };
  const menu = useMenuDeRespostas(texto, escolher);
  return { menu, escolher, semNome: faltouNome && temVariavelDeNome(texto) };
}

function SobreOCampo({ resposta }: { resposta: ReturnType<typeof useRespostaRapida> }) {
  return (
    <>
      {resposta.menu.aberto && (
        <MenuDeRespostasRapidas menu={resposta.menu} aoEscolher={resposta.escolher} />
      )}
      {resposta.semNome && <AvisoSemNome />}
    </>
  );
}

// a caixa de mensagem do WhatsApp: emoji, clipe, campo e microfone que vira enviar (spec 005)
export function CaixaDeMensagem({ euId, conversaId, canal, nome, enviar, escolherArquivo }: Props) {
  const { texto, setTexto, cursor, aoSelecionar, inserir, substituir } = useTexto(euId, conversaId);
  const resposta = useRespostaRapida(texto, nome, substituir);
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
    <div className="relative flex flex-1 items-end gap-1">
      <SobreOCampo resposta={resposta} />
      <SeletorDeEmoji aoEscolher={inserir} />
      <MenuDoClipe canal={canal} aoEscolher={escolherArquivo} />
      <CampoDeTexto
        texto={texto}
        cursor={cursor}
        aoMudar={setTexto}
        aoSelecionar={aoSelecionar}
        aoEnviar={mandar}
        aoTeclar={resposta.menu.teclar}
      />
      {texto.trim() === "" ? (
        <BotaoGravar pedindo={fase === "pedindo"} aoGravar={() => void gravador.comecar()} />
      ) : (
        <BotaoEnviar sobra={sobra} aoEnviar={mandar} />
      )}
    </div>
  );
}

function BotaoGravar({ pedindo, aoGravar }: { pedindo: boolean; aoGravar: () => void }) {
  return (
    <BotaoDaCaixa rotulo="Gravar áudio" disabled={pedindo} onClick={aoGravar}>
      <IconeMicrofone />
    </BotaoDaCaixa>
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

function AvisoSemNome() {
  return (
    <p
      role="alert"
      className="absolute right-0 bottom-full left-0 mb-1 px-2 text-xs font-medium text-atencao"
    >
      Contato sem nome. Edite antes de enviar
    </p>
  );
}
