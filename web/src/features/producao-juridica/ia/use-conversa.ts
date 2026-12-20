import { useState } from "react";

import { motivoDoErro, usePerguntarIaJuridica } from "../api/ia";
import type { Mensagem } from "./balao";
import { lerAnexo } from "./ler-anexo";

// a conversa vive só na memória da tela (spec 034, A DEFINIR 11); vão as últimas 12
const MAXIMO_DO_HISTORICO = 12;

export interface Anexo {
  nome: string;
  texto: string;
}

function useAnexo(setAviso: (a: string | null) => void) {
  const [anexo, setAnexo] = useState<Anexo | null>(null);
  const [lendo, setLendo] = useState(false);
  const anexar = async (f: File) => {
    setLendo(true);
    setAviso(null);
    const r = await lerAnexo(f);
    setLendo(false);
    if (r.ok) setAnexo({ nome: r.nome, texto: r.texto });
    else setAviso(r.motivo);
  };
  return { anexo, setAnexo, lendo, anexar };
}

// o servidor recebe só papel e texto; as fontes ficam na tela
function historicoDe(mensagens: Mensagem[]) {
  return mensagens.slice(-MAXIMO_DO_HISTORICO).map((m) => ({ papel: m.papel, texto: m.texto }));
}

type Resposta = Awaited<ReturnType<ReturnType<typeof usePerguntarIaJuridica>["mutateAsync"]>>;

function respostaDe(r: Resposta): Mensagem {
  return {
    papel: "assistente",
    texto: r.resposta,
    fontes: r.fontes,
    semConsulta: r.pesquisaWebIndisponivel === true,
  };
}

export function useConversa() {
  const [mensagens, setMensagens] = useState<Mensagem[]>([]);
  const [entrada, setEntrada] = useState("");
  const [aviso, setAviso] = useState<string | null>(null);
  const a = useAnexo(setAviso);
  const { anexo, setAnexo } = a;
  const perguntar = usePerguntarIaJuridica();

  const enviar = async () => {
    const texto = entrada.trim();
    if (texto === "") return setAviso("Escreva sua pergunta.");
    const historico = historicoDe(mensagens);
    setMensagens([...mensagens, { papel: "usuario", texto }]);
    setEntrada("");
    setAviso(null);
    try {
      const r = await perguntar.mutateAsync({ mensagem: texto, historico, anexo });
      setMensagens((atual) => [...atual, respostaDe(r)]);
      setAnexo(null); // o anexo vale só para a pergunta em que foi enviado
    } catch (erro) {
      setMensagens(mensagens);
      setEntrada(texto);
      setAviso(motivoDoErro(erro));
    }
  };

  const limpar = () => {
    setMensagens([]);
    setAviso(null);
    setAnexo(null);
  };

  return {
    ...a,
    mensagens,
    entrada,
    setEntrada,
    aviso,
    pensando: perguntar.isPending,
    enviar,
    limpar,
  };
}

export type Conversa = ReturnType<typeof useConversa>;
