import { useMemo, useState } from "react";

import { ErroDaApi } from "@/api/erro";
import { FolhaDoFormulario, paraEnvio, type Respostas } from "@/ui/formulario";

import {
  ErroNaPergunta,
  falhaDe,
  useEnviar,
  type Envio,
  type Falha,
  type FormularioPublico,
  type Recebido,
} from "../api/formulario";
import { Capa } from "./capa";
import { Captcha } from "./captcha";

interface Props {
  token: string;
  formulario: FormularioPublico;
  aoEnviar: (recebido: Recebido) => void;
}

const TEXTO_DO_ENVIO: Record<Falha, string> = {
  indisponivel: "Formulário indisponível",
  muitos: "Muitos envios, tente mais tarde",
  grande: "Os arquivos passam de 10 MB juntos. Envie arquivos menores.",
  falha: "Não foi possível enviar. Confira a conexão e tente de novo.",
};

function erroNaPergunta(erro: Error | null) {
  if (!(erro instanceof ErroNaPergunta)) return undefined;
  return { perguntaId: erro.perguntaId, texto: erro.titulo ?? "Confira esta resposta." };
}

// 422 sem pergunta (ex.: captcha) tem motivo próprio do servidor; o resto usa o texto genérico por status
function textoGeral(erro: Error | null): string {
  if (erro instanceof ErroDaApi && erro.status === 422 && erro.titulo !== undefined)
    return erro.titulo;
  return TEXTO_DO_ENVIO[falhaDe(erro)];
}

function Alerta({ texto }: { texto: string }) {
  return (
    <p role="alert" className="text-sm text-destructive">
      {texto}
    </p>
  );
}

// o envio: confere o captcha, monta JSON ou multipart e recomeça o captcha depois de um erro
function useEnvioDaPagina(
  token: string,
  formulario: FormularioPublico,
  aoEnviar: Props["aoEnviar"],
) {
  const [isca, setIsca] = useState("");
  const [captcha, setCaptcha] = useState<string>();
  // o token do Turnstile vale um envio só: depois de um erro, o widget recomeça
  const [rodadaDoCaptcha, setRodadaDoCaptcha] = useState(0);
  const [semCaptcha, setSemCaptcha] = useState(false);
  const enviar = useEnviar(token);
  const comCaptcha = formulario.captchaLigado === true;
  const mandar = (respostas: Respostas) => {
    setSemCaptcha(comCaptcha && captcha === undefined);
    if (comCaptcha && captcha === undefined) return;
    const { respostas: lista, arquivos } = paraEnvio(formulario.perguntas, respostas);
    const envio: Envio = { respostas: lista };
    if (captcha !== undefined) envio.turnstileToken = captcha;
    if (isca !== "") envio.nm_hp_x = isca;
    const recomecar = () => {
      setCaptcha(undefined);
      setRodadaDoCaptcha((n) => n + 1);
    };
    enviar.mutate({ envio, arquivos }, { onSuccess: aoEnviar, onError: recomecar });
  };
  return { enviar, mandar, isca, setIsca, setCaptcha, rodadaDoCaptcha, semCaptcha, comCaptcha };
}

export function Preenchimento({ token, formulario, aoEnviar }: Props) {
  const e = useEnvioDaPagina(token, formulario, aoEnviar);
  const { enviar } = e;
  const geral = enviar.isError && !(enviar.error instanceof ErroNaPergunta);
  // um objeto por erro: a folha só pula para a página da pergunta quando chega erro novo
  const erro = useMemo(() => erroNaPergunta(enviar.error), [enviar.error]);
  return (
    <FolhaDoFormulario
      nome={formulario.nome}
      descricao={formulario.descricao}
      perguntas={formulario.perguntas}
      textoBotao={formulario.textoBotao}
      enviando={enviar.isPending}
      erro={erro}
      corPrimaria={formulario.tema?.corPrimaria}
      topo={<Capa token={token} capa={formulario.capa} />}
      extra={
        <>
          <Isca valor={e.isca} aoMudar={e.setIsca} />
          {e.comCaptcha && <Captcha key={e.rodadaDoCaptcha} aoResolver={e.setCaptcha} />}
          {e.semCaptcha && <Alerta texto="Confirme a verificação contra robôs antes de enviar." />}
          {geral && <Alerta texto={textoGeral(enviar.error)} />}
        </>
      }
      aoEnviar={e.mandar}
    />
  );
}

// campo-isca: fora da tela e fora do Tab (não display:none, que robô ignora); gente nunca preenche
function Isca({ valor, aoMudar }: { valor: string; aoMudar: (v: string) => void }) {
  return (
    <div aria-hidden="true" className="absolute -left-[10000px] h-px w-px overflow-hidden">
      <label htmlFor="nm_hp_x">Deixe em branco</label>
      <input
        id="nm_hp_x"
        name="nm_hp_x"
        type="text"
        tabIndex={-1}
        autoComplete="off"
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}
