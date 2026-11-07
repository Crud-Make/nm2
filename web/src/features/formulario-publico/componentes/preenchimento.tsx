import { useState } from "react";

import { FolhaDoFormulario, paraEnvio } from "@/ui/formulario";

import {
  ErroNaPergunta,
  falhaDe,
  useEnviar,
  type FormularioPublico,
  type Recebido,
} from "../api/formulario";

interface Props {
  token: string;
  formulario: FormularioPublico;
  aoEnviar: (recebido: Recebido) => void;
}

const TEXTO_DO_ENVIO = {
  indisponivel: "Formulário indisponível",
  muitos: "Muitos envios, tente mais tarde",
  falha: "Não foi possível enviar. Confira a conexão e tente de novo.",
};

function erroNaPergunta(erro: Error | null) {
  if (!(erro instanceof ErroNaPergunta)) return undefined;
  return { perguntaId: erro.perguntaId, texto: erro.titulo ?? "Confira esta resposta." };
}

export function Preenchimento({ token, formulario, aoEnviar }: Props) {
  const [isca, setIsca] = useState("");
  const enviar = useEnviar(token);
  const geral = enviar.isError && !(enviar.error instanceof ErroNaPergunta);
  return (
    <FolhaDoFormulario
      nome={formulario.nome}
      descricao={formulario.descricao}
      perguntas={formulario.perguntas}
      textoBotao={formulario.textoBotao}
      enviando={enviar.isPending}
      erro={erroNaPergunta(enviar.error)}
      extra={
        <>
          <Isca valor={isca} aoMudar={setIsca} />
          {geral && (
            <p role="alert" className="text-sm text-destructive">
              {TEXTO_DO_ENVIO[falhaDe(enviar.error)]}
            </p>
          )}
        </>
      }
      aoEnviar={(respostas) => {
        const corpo = { respostas: paraEnvio(formulario.perguntas, respostas) };
        enviar.mutate(isca === "" ? corpo : { ...corpo, nm_hp_x: isca }, { onSuccess: aoEnviar });
      }}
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
