import { useRef, useState, type ReactNode, type RefObject } from "react";

import { Button } from "@/ui/button";

import { baixarArquivo, tamanhoLegivel } from "../../lib/conversores/arquivo";
import { AvisoDeErro, Janela } from "../escaner/janela";
import { ListaDeImagens } from "./lista-de-imagens";
import { useConversor, type Conversor, type Resultado } from "./use-conversor";

// O que a conversão leva e o que não leva, mostrado ANTES de converter (NM ONE formatos.tsx:52).
const LIMITES =
  "Cada imagem vira uma página, na ordem que você deixar. A folha fica em pé ou deitada conforme a foto.";

interface Props {
  aoFechar: () => void;
  /** Bloco "Guardar na pasta" do cliente com o PDF pronto. */
  guardar?: (resultado: Resultado) => ReactNode;
}

// Conversor de documentos (NM ONE src/components/documentos/ConversorDocumentos.tsx), só com
// "Imagem para PDF": as outras conversões dependem de bibliotecas que não estão no projeto.
export function ConversorDocumentos({ aoFechar, guardar }: Props) {
  const conversor = useConversor();
  const inputRef = useRef<HTMLInputElement>(null);
  const escolher = () => inputRef.current?.click();

  return (
    <Janela
      titulo="Imagem para PDF"
      subtitulo="Junta fotos JPG ou PNG num PDF só"
      aoFechar={aoFechar}
    >
      <CampoDeImagens inputRef={inputRef} aoReceber={conversor.receber} />
      <section className="flex min-h-0 flex-1 flex-col gap-5 overflow-y-auto p-5 sm:p-7">
        <p className="rounded-lg border bg-muted/30 px-3.5 py-3 text-xs leading-relaxed text-muted-foreground">
          {LIMITES}
        </p>
        {conversor.resultado ? (
          <Pronto conversor={conversor} resultado={conversor.resultado} guardar={guardar} />
        ) : conversor.imagens.length === 0 ? (
          <AreaDeSoltar aoEscolher={escolher} aoSoltar={conversor.receber} />
        ) : (
          <>
            <ListaDeImagens conversor={conversor} aoAdicionar={escolher} />
            <Acoes conversor={conversor} />
          </>
        )}
        <AvisoDeErro texto={conversor.erro} />
      </section>
    </Janela>
  );
}

function AreaDeSoltar({
  aoEscolher,
  aoSoltar,
}: {
  aoEscolher: () => void;
  aoSoltar: (a: File[]) => void;
}) {
  const [arrastando, setArrastando] = useState(false);
  return (
    <button
      type="button"
      onClick={aoEscolher}
      onDragOver={(e) => {
        e.preventDefault();
        setArrastando(true);
      }}
      onDragLeave={() => setArrastando(false)}
      onDrop={(e) => {
        e.preventDefault();
        setArrastando(false);
        aoSoltar(Array.from(e.dataTransfer.files));
      }}
      className={`flex flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed px-6 py-12 text-center ${arrastando ? "border-primary bg-primary/5" : "hover:border-primary/50"}`}
    >
      <p className="text-sm font-semibold">
        {arrastando ? "Pode soltar" : "Arraste as imagens aqui"}
      </p>
      <p className="text-xs text-muted-foreground">
        ou <span className="font-medium text-primary">clique para escolher</span>
      </p>
      <span className="text-[11px] text-muted-foreground">Aceita JPG, PNG ou WEBP</span>
    </button>
  );
}

function Acoes({ conversor }: { conversor: Conversor }) {
  if (conversor.convertendo) {
    const pct = Math.round(conversor.progresso * 100);
    return (
      <div className="space-y-2" aria-live="polite">
        <div className="flex items-center justify-between text-xs">
          <span>Convertendo…</span>
          {pct > 0 && <span className="text-muted-foreground tabular-nums">{pct}%</span>}
        </div>
        <div className="h-1.5 overflow-hidden rounded-sm bg-muted">
          <div
            className="h-full rounded-sm bg-primary"
            style={{ width: `${Math.max(8, pct)}%` }}
          />
        </div>
      </div>
    );
  }
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Button className="h-11 px-6" onClick={() => void conversor.converter()}>
        Converter para PDF
      </Button>
      <Button variante="fantasma" className="h-11" onClick={conversor.limpar}>
        Cancelar
      </Button>
    </div>
  );
}

interface PropsDoPronto {
  conversor: Conversor;
  resultado: Resultado;
  guardar?: (resultado: Resultado) => ReactNode;
}

function Pronto({ conversor, resultado, guardar }: PropsDoPronto) {
  return (
    <div className="space-y-4 rounded-lg border p-5" role="status">
      <div>
        <p className="text-base font-semibold">Pronto</p>
        <p className="truncate text-sm text-muted-foreground" title={resultado.nome}>
          {resultado.nome} ·{" "}
          <span className="tabular-nums">{tamanhoLegivel(resultado.blob.size)}</span>
        </p>
      </div>
      <div className="flex flex-wrap gap-2">
        <Button className="h-11 px-6" onClick={() => baixarArquivo(resultado.blob, resultado.nome)}>
          Baixar PDF
        </Button>
        <Button variante="fantasma" className="h-11" onClick={conversor.limpar}>
          Converter outro
        </Button>
      </div>
      {guardar?.(resultado)}
    </div>
  );
}

interface PropsDoCampo {
  inputRef: RefObject<HTMLInputElement | null>;
  aoReceber: (arquivos: File[]) => void;
}

function CampoDeImagens({ inputRef, aoReceber }: PropsDoCampo) {
  return (
    <input
      ref={inputRef}
      type="file"
      accept="image/jpeg,image/png,image/webp"
      multiple
      className="hidden"
      aria-label="Imagens"
      onChange={(e) => {
        aoReceber(Array.from(e.currentTarget.files ?? []));
        e.currentTarget.value = "";
      }}
    />
  );
}
