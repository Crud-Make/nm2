import { useState } from "react";

import { Button } from "@/ui/button";

import type { EscritasDoFormulario, Formulario } from "../../api/formularios";
import { ErroPerto, mensagemDoErro } from "../erro-perto";

interface Props {
  formulario: Formulario;
  escritas: EscritasDoFormulario;
}

// o endereço da página pública (rota /f/$token do app)
const linkPublico = (token: string) => `${window.location.origin}/f/${token}`;

export function AcoesDoFormulario({ formulario: f, escritas }: Props) {
  const { agir } = escritas;
  const link = linkPublico(f.token);
  return (
    <div className="flex flex-col gap-2 rounded-lg border px-3 py-2">
      <div className="flex flex-wrap items-center gap-2">
        <p className="flex-1 text-[13px]">
          {f.publicado
            ? "Publicado: quem tem o link responde."
            : "Despublicado: o link mostra “Formulário indisponível”."}
        </p>
        <Button
          variante={f.publicado ? "contorno" : "padrao"}
          className="h-8"
          disabled={agir.isPending}
          onClick={() => agir.mutate({ id: f.id, tipo: f.publicado ? "despublicar" : "publicar" })}
        >
          {f.publicado ? "Despublicar formulário" : "Publicar formulário"}
        </Button>
      </div>
      <div className="flex flex-wrap items-center gap-2">
        <code className="min-w-0 flex-1 truncate text-[13px] text-texto-2">{link}</code>
        <CopiarLink link={link} />
        <GerarLinkNovo
          ocupado={agir.isPending}
          aoGerar={() => agir.mutate({ id: f.id, tipo: "novo-token" })}
        />
      </div>
      <ErroPerto texto={mensagemDoErro(agir.error)} />
    </div>
  );
}

function CopiarLink({ link }: { link: string }) {
  const [estado, setEstado] = useState<"copiado" | "falhou">();
  const copiar = () =>
    navigator.clipboard.writeText(link).then(
      () => setEstado("copiado"),
      () => setEstado("falhou"),
    );
  return (
    <>
      <Button variante="contorno" className="h-8" onClick={() => void copiar()}>
        {estado === "copiado" ? "Link copiado" : "Copiar link"}
      </Button>
      {estado === "falhou" && <ErroPerto texto={`Não foi possível copiar. O link é ${link}`} />}
    </>
  );
}

// o link antigo para na hora: pede confirmação antes
function GerarLinkNovo({ ocupado, aoGerar }: { ocupado: boolean; aoGerar: () => void }) {
  const [confirmar, setConfirmar] = useState(false);
  if (!confirmar) {
    return (
      <Button variante="contorno" className="h-8" onClick={() => setConfirmar(true)}>
        Gerar link novo
      </Button>
    );
  }
  return (
    <span className="flex flex-wrap items-center gap-2 text-[13px]">
      O link atual para de funcionar.
      <Button
        className="h-8"
        disabled={ocupado}
        onClick={() => {
          aoGerar();
          setConfirmar(false);
        }}
      >
        Confirmar: gerar link novo
      </Button>
      <Button variante="fantasma" className="h-8" onClick={() => setConfirmar(false)}>
        Cancelar
      </Button>
    </span>
  );
}
