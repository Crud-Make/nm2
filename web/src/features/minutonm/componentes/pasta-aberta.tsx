import { useState } from "react";

import { Button } from "@/ui/button";

import {
  useApagarPasta,
  useEnviarDocumento,
  type PastaBiblioteca,
} from "../api/biblioteca";
import { mensagemDaBiblioteca } from "../formatacao-da-biblioteca";
import { Compartilhar } from "./compartilhar";
import { EscolherArquivo } from "./escolher-arquivo";
import { ItensDaPasta } from "./itens-da-pasta";
import { NovaPasta } from "./nova-pasta";
import { PorNaPasta } from "./por-na-pasta";

interface Props {
  pasta: PastaBiblioteca;
  aoAbrir: (id: string) => void;
  aoApagar: () => void;
}

const PERMISSAO: Record<PastaBiblioteca["permissao"], string> = {
  dono: "Sua pasta",
  editar: "Compartilhada com você: pode editar",
  ver: "Compartilhada com você: só ver",
};

// editar = pôr e tirar itens e criar subpasta; compartilhar e apagar, só o dono
export function PastaAberta({ pasta, aoAbrir, aoApagar }: Props) {
  const edita = pasta.permissao !== "ver";
  return (
    <div className="space-y-4">
      <Cabecalho pasta={pasta} aoApagar={aoApagar} />
      {edita && <Acrescentar pasta={pasta} aoAbrir={aoAbrir} />}
      <ItensDaPasta pastaId={pasta.id} />
    </div>
  );
}

function Cabecalho({ pasta, aoApagar }: Pick<Props, "pasta" | "aoApagar">) {
  const apagar = useApagarPasta();
  const [compartilhando, setCompartilhando] = useState(false);
  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <Titulo pasta={pasta} />
        {pasta.permissao === "dono" && (
          <div className="flex gap-2">
            <Button
              variante="contorno"
              aria-expanded={compartilhando}
              onClick={() => setCompartilhando(!compartilhando)}
            >
              Compartilhar pasta
            </Button>
            <Button
              variante="fantasma"
              disabled={apagar.isPending}
              onClick={() => apagar.mutate(pasta.id, { onSuccess: aoApagar })}
            >
              Apagar pasta
            </Button>
          </div>
        )}
      </div>
      {apagar.isError && (
        <Erro mensagem={mensagemDaBiblioteca(apagar.error, "apagar a pasta")} />
      )}
      {compartilhando && (
        <Compartilhar
          alvo="pasta"
          id={pasta.id}
          nome={pasta.nome}
          aoTerminar={() => setCompartilhando(false)}
        />
      )}
    </div>
  );
}

function Titulo({ pasta }: { pasta: PastaBiblioteca }) {
  return (
    <div>
      <h3 className="text-base font-semibold">{pasta.nome}</h3>
      <p className="text-sm text-muted-foreground">
        {PERMISSAO[pasta.permissao]}
      </p>
    </div>
  );
}

function Erro({ mensagem }: { mensagem: string }) {
  return (
    <p role="alert" className="text-sm text-destructive">
      {mensagem}
    </p>
  );
}

type Aberto = "subpasta" | "por" | null;

// enviar documento ou peça pronta, pôr modelo, prompt ou artigo, criar subpasta
function Acrescentar({ pasta, aoAbrir }: Pick<Props, "pasta" | "aoAbrir">) {
  const [aberto, setAberto] = useState<Aberto>(null);
  const alternar = (qual: Aberto) => setAberto(aberto === qual ? null : qual);
  return (
    <div className="space-y-2">
      <div className="flex flex-wrap gap-2">
        <Enviar pastaId={pasta.id} />
        <Button
          variante="contorno"
          aria-expanded={aberto === "por"}
          onClick={() => alternar("por")}
        >
          Pôr modelo, prompt ou artigo
        </Button>
        <Button
          variante="contorno"
          aria-expanded={aberto === "subpasta"}
          onClick={() => alternar("subpasta")}
        >
          Nova subpasta
        </Button>
      </div>
      {aberto === "subpasta" && (
        <NovaPasta rotulo="Nova subpasta" paiId={pasta.id} aoCriar={aoAbrir} />
      )}
      {aberto === "por" && <PorNaPasta pastaId={pasta.id} />}
    </div>
  );
}

const ACEITA =
  "application/pdf,.pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document,.docx";

// PDF ou .docx; o texto é lido em segundo plano, como o do processo
function Enviar({ pastaId }: { pastaId: string }) {
  const enviar = useEnviarDocumento();
  const escolher = (tipo: "documento" | "peca") => (arquivo: File) =>
    enviar.mutate({ pastaId, tipo, arquivo });
  return (
    <>
      <EscolherArquivo
        rotulo="Enviar documento"
        aceita={ACEITA}
        ocupado={enviar.isPending}
        aoEscolher={escolher("documento")}
      />
      <EscolherArquivo
        rotulo="Enviar peça pronta"
        aceita={ACEITA}
        ocupado={enviar.isPending}
        aoEscolher={escolher("peca")}
      />
      {enviar.isError && (
        <div className="w-full">
          <Erro
            mensagem={mensagemDaBiblioteca(enviar.error, "enviar o arquivo")}
          />
        </div>
      )}
    </>
  );
}
