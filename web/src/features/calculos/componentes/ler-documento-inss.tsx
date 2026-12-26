import { cn } from "cn";
import { useRef, useState, type DragEvent } from "react";

import { Recuado } from "./campos";
import { PropostaDoDocumento } from "./proposta-do-documento";
import {
  useLeituraDoDocumento,
  type CamposLidos,
  type LeituraDoDocumento,
} from "./use-leitura-do-documento";

/*
 * Anexar o documento do INSS e deixar a IA propor a DIB e a RMI. A leitura é do servidor
 * (spec 035, itens 14 a 17); aqui a pessoa confere campo a campo antes de preencher.
 */
export function LerDocumentoDoInss({ aoConfirmar }: { aoConfirmar: (c: CamposLidos) => void }) {
  const l = useLeituraDoDocumento(aoConfirmar);
  return (
    <Recuado className="space-y-3">
      <p className="text-sm font-medium">Preencher a partir do documento do INSS</p>
      {l.proposta === undefined ? (
        <AreaDeEnvio l={l} />
      ) : (
        <PropostaDoDocumento l={l} p={l.proposta} />
      )}
      {l.erro !== null && (
        <p role="alert" className="text-xs text-destructive">
          {l.erro}
        </p>
      )}
      {l.preenchidos !== null && (
        <p role="status" className="text-xs text-muted-foreground">
          {l.preenchidos === 1 ? "1 campo preenchido" : `${l.preenchidos} campos preenchidos`}.
          Confira antes de calcular.
        </p>
      )}
    </Recuado>
  );
}

// arrastar e soltar ou clicar: os dois caem no mesmo envio
function useArrasto(pegar: (lista: FileList | null) => void) {
  const [arrastando, setArrastando] = useState(false);
  const parar = (e: DragEvent) => {
    e.preventDefault();
    setArrastando(false);
  };
  return {
    arrastando,
    onDragOver: (e: DragEvent) => {
      e.preventDefault();
      setArrastando(true);
    },
    onDragLeave: () => setArrastando(false),
    onDrop: (e: DragEvent) => {
      parar(e);
      pegar(e.dataTransfer.files);
    },
  };
}

function AreaDeEnvio({ l }: { l: LeituraDoDocumento }) {
  const entrada = useRef<HTMLInputElement>(null);
  const pegar = (lista: FileList | null) => {
    const arquivo = lista?.[0];
    if (arquivo !== undefined) l.enviar(arquivo);
  };
  const { arrastando, ...arrasto } = useArrasto(pegar);
  return (
    <>
      <button
        type="button"
        disabled={l.lendo}
        onClick={() => entrada.current?.click()}
        {...arrasto}
        className={cn(
          "w-full rounded-lg border border-dashed p-4 text-center transition-colors",
          arrastando
            ? "border-canal-acento bg-canal-acento-suave"
            : "border-border hover:bg-pairar",
        )}
      >
        <TextoDoEnvio l={l} />
      </button>
      <input
        ref={entrada}
        type="file"
        aria-label="Documento do INSS"
        accept="application/pdf,image/jpeg,image/png,image/webp,image/gif"
        className="hidden"
        onChange={(e) => {
          pegar(e.target.files);
          e.target.value = "";
        }}
      />
    </>
  );
}

function TextoDoEnvio({ l }: { l: LeituraDoDocumento }) {
  if (l.lendo) return <span className="text-sm">Lendo {l.nomeDoArquivo}...</span>;
  return (
    <>
      <span className="block text-sm font-medium">
        Arraste o arquivo aqui ou clique para escolher
      </span>
      <span className="mt-1 block text-xs text-muted-foreground">
        Carta de concessão, comunicado de decisão ou extrato do processo administrativo. PDF até 10
        MB ou foto.
      </span>
    </>
  );
}
