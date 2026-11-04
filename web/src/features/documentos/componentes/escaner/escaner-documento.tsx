import { useEffect, useRef, type ReactNode, type RefObject } from "react";

import { estaNoCelular } from "../../lib/conversores/arquivo";
import { EtapaAjustar } from "./etapa-ajustar";
import { EtapaFotografar } from "./etapa-fotografar";
import { EtapaGuardar } from "./etapa-guardar";
import { AvisoDeErro, Janela } from "./janela";
import { Passos, type Etapa } from "./passos";
import { useEscaner, type Escaner, type PdfPronto } from "./use-escaner";

interface Props {
  aoFechar: () => void;
  /** Fotos já tiradas pelo ícone do topo: a janela abre direto no "Ajustar". */
  arquivosIniciais?: File[];
  /** Bloco "Guardar na pasta" com o PDF pronto e a origem do anexo. */
  guardar?: (pdf: PdfPronto, origem: "celular" | "scanner") => ReactNode;
}

// Scanner de documentos (NM ONE src/components/documentos/EscanerDocumento.tsx). A câmera é a
// do próprio celular: o campo de arquivo com "capture" abre a câmera traseira direto.
export function EscanerDocumento({ aoFechar, arquivosIniciais, guardar }: Props) {
  const escaner = useEscaner();
  const cameraRef = useRef<HTMLInputElement>(null);
  const galeriaRef = useRef<HTMLInputElement>(null);
  const celular = estaNoCelular();
  const { etapa, adicionar } = escaner;

  useEffect(() => {
    if (arquivosIniciais?.length) void adicionar(arquivosIniciais);
    // Só na abertura: as fotos do topo entram uma vez.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const receber = (campo: HTMLInputElement) => {
    void adicionar(Array.from(campo.files ?? []));
    campo.value = "";
  };
  const subtitulo = subtituloDe(etapa, escaner.paginas.length);

  return (
    <Janela
      titulo="Escanear documento"
      subtitulo={subtitulo}
      aoFechar={aoFechar}
      extra={<Passos atual={etapa} />}
    >
      <CamposDeFoto cameraRef={cameraRef} galeriaRef={galeriaRef} aoReceber={receber} />
      {escaner.erro && (
        <div className="px-5 pt-3">
          <AvisoDeErro texto={escaner.erro} />
        </div>
      )}
      <CorpoDoEscaner
        escaner={escaner}
        celular={celular}
        abrir={(ref) => ref.current?.click()}
        cameraRef={cameraRef}
        galeriaRef={galeriaRef}
        guardar={guardar}
      />
    </Janela>
  );
}

function subtituloDe(etapa: Etapa, paginas: number): string {
  if (etapa === "fotografar") return "Use a câmera do celular para digitalizar o papel";
  if (etapa === "ajustar")
    return `${paginas} ${paginas === 1 ? "página" : "páginas"} · deixe cada uma bem legível`;
  return "Escolha a pasta do cliente";
}

interface PropsDosCampos {
  cameraRef: RefObject<HTMLInputElement | null>;
  galeriaRef: RefObject<HTMLInputElement | null>;
  aoReceber: (campo: HTMLInputElement) => void;
}

function CamposDeFoto({ cameraRef, galeriaRef, aoReceber }: PropsDosCampos) {
  return (
    <>
      <input
        ref={cameraRef}
        type="file"
        accept="image/*"
        capture="environment"
        className="hidden"
        aria-label="Câmera"
        onChange={(e) => aoReceber(e.currentTarget)}
      />
      <input
        ref={galeriaRef}
        type="file"
        accept="image/*"
        multiple
        className="hidden"
        aria-label="Fotos do documento"
        onChange={(e) => aoReceber(e.currentTarget)}
      />
    </>
  );
}

interface PropsDoCorpo {
  escaner: Escaner;
  celular: boolean;
  abrir: (ref: RefObject<HTMLInputElement | null>) => void;
  cameraRef: RefObject<HTMLInputElement | null>;
  galeriaRef: RefObject<HTMLInputElement | null>;
  guardar: Props["guardar"];
}

function CorpoDoEscaner({ escaner, celular, abrir, cameraRef, galeriaRef, guardar }: PropsDoCorpo) {
  const { etapa, pdf } = escaner;
  return (
    <>
      {etapa === "fotografar" && (
        <EtapaFotografar
          celular={celular}
          carregando={escaner.carregando}
          aoAbrirCamera={() => abrir(cameraRef)}
          aoAbrirGaleria={() => abrir(galeriaRef)}
        />
      )}
      {etapa === "ajustar" && (
        <EtapaAjustar
          escaner={escaner}
          aoAdicionar={() => abrir(celular ? cameraRef : galeriaRef)}
        />
      )}
      {etapa === "guardar" && pdf && (
        <EtapaGuardar
          escaner={escaner}
          pdf={pdf}
          guardar={guardar?.(pdf, celular ? "celular" : "scanner")}
        />
      )}
    </>
  );
}
