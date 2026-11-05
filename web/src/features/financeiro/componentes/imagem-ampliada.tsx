import { useCallback, useEffect, useMemo, useRef, useState } from "react";

import { Button } from "@/ui/button";

import { useImagemDoComprovante } from "../api/comprovantes";

function useUrlLocal(arquivo: Blob | undefined) {
  const url = useMemo(
    () => (arquivo === undefined ? undefined : URL.createObjectURL(arquivo)),
    [arquivo],
  );
  useEffect(
    () => () => {
      if (url !== undefined) URL.revokeObjectURL(url);
    },
    [url],
  );
  return url;
}

// Escape fecha, o Tab fica no "Fechar" e o foco volta para a miniatura ao sair
function useDialogo(aoFechar: () => void) {
  const fechar = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    const antes = document.activeElement;
    fechar.current?.focus();
    const tecla = (e: KeyboardEvent) => {
      if (e.key === "Escape") aoFechar();
      if (e.key === "Tab") {
        e.preventDefault();
        fechar.current?.focus();
      }
    };
    document.addEventListener("keydown", tecla);
    return () => {
      document.removeEventListener("keydown", tecla);
      if (antes instanceof HTMLElement) antes.focus();
    };
  }, [aoFechar]);
  return fechar;
}

function Ampliada({ url, aoFechar }: { url: string; aoFechar: () => void }) {
  const fechar = useDialogo(aoFechar);
  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/60 p-4" onClick={aoFechar}>
      <div
        role="dialog"
        aria-modal="true"
        aria-label="Comprovante"
        className="flex max-h-full w-full max-w-2xl flex-col gap-2 rounded-lg border bg-background p-2"
        onClick={(e) => e.stopPropagation()}
      >
        <img
          src={url}
          alt="Comprovante"
          className="max-h-[80vh] w-full rounded-md object-contain"
        />
        <Button ref={fechar} variante="contorno" className="h-8 self-end" onClick={aoFechar}>
          Fechar
        </Button>
      </div>
    </div>
  );
}

// miniatura ao lado do valor, para conferir com os próprios olhos; um clique abre a imagem inteira
export function ImagemAmpliada({ id, temImagem }: { id: string; temImagem: boolean }) {
  const imagem = useImagemDoComprovante(id, temImagem);
  const url = useUrlLocal(imagem.data);
  const [aberta, setAberta] = useState(false);
  const aoFechar = useCallback(() => setAberta(false), []);

  if (!temImagem || imagem.isError || url === undefined) {
    const rotulo = !temImagem || imagem.isError ? "Sem imagem" : "Carregando a imagem";
    return (
      <span
        title={rotulo}
        aria-label={rotulo}
        className={`grid size-10 shrink-0 place-items-center rounded-lg bg-muted text-[10px] text-muted-foreground ${imagem.isPending && temImagem ? "animate-pulse" : ""}`}
      >
        {!temImagem || imagem.isError ? "sem" : null}
      </span>
    );
  }
  return (
    <>
      <button
        type="button"
        onClick={() => setAberta(true)}
        title="Ver o comprovante inteiro"
        aria-label="Ver o comprovante inteiro"
        className="size-10 shrink-0 overflow-hidden rounded-lg bg-muted ring-1 ring-border hover:ring-primary/60"
      >
        <img src={url} alt="" className="size-full object-cover" />
      </button>
      {aberta ? <Ampliada url={url} aoFechar={aoFechar} /> : null}
    </>
  );
}
