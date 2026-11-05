import { useRef, useState, type RefObject } from "react";

import type { OrigemDoDocumento } from "../api/guardar";
import { estaNoCelular } from "../lib/conversores/arquivo";
import { ConversorDocumentos } from "./conversor/conversor-documentos";
import { EscanerDocumento } from "./escaner/escaner-documento";
import { GuardarNaPasta } from "./guardar-na-pasta";
import { CAMERA, CONVERTER, ESCANEAR, ESCUDO, GALERIA, SETA_DIREITA } from "./icones-do-topo";
import { Cabecalho, IconeDaOpcao, Opcao, PainelDoTopo, Tracos } from "./painel-do-topo";

interface Props {
  aoAbrirPasta: (pastaId: string) => void;
}

type Aberto = { tipo: "escaner"; arquivos?: File[] } | { tipo: "conversor" } | null;
type Escolha = "camera" | "galeria" | "scanner";
type ItemDoPainel = { tracos: string[]; titulo: string; descricao: string; acao: Escolha };

// Escanear e Converter no topo (NM ONE AppLayout.tsx:43): cada ícone abre um painel com as
// opções; a escolhida abre a janela, com "Guardar na pasta" no fim.
export function AcoesDeDocumentoNoTopo({ aoAbrirPasta }: Props) {
  const [aberto, setAberto] = useState<Aberto>(null);
  const cameraRef = useRef<HTMLInputElement>(null);
  const galeriaRef = useRef<HTMLInputElement>(null);
  const fechar = () => setAberto(null);
  const guardar = (pdf: { blob: Blob; nome: string }, origem: OrigemDoDocumento) => (
    <GuardarNaPasta
      key={pdf.nome}
      arquivo={pdf.blob}
      nomeSugerido={pdf.nome}
      origem={origem}
      aoAbrirPasta={(id) => {
        fechar();
        aoAbrirPasta(id);
      }}
    />
  );
  return (
    <>
      <CamposDeFoto
        cameraRef={cameraRef}
        galeriaRef={galeriaRef}
        aoReceber={(arquivos) => setAberto({ tipo: "escaner", arquivos })}
      />
      <PainelEscanear
        aoEscolher={(tipo) => {
          if (tipo === "scanner") setAberto({ tipo: "escaner" });
          else (tipo === "camera" ? cameraRef : galeriaRef).current?.click();
        }}
      />
      <PainelConverter aoEscolher={() => setAberto({ tipo: "conversor" })} />
      {aberto?.tipo === "escaner" && (
        <EscanerDocumento aoFechar={fechar} arquivosIniciais={aberto.arquivos} guardar={guardar} />
      )}
      {aberto?.tipo === "conversor" && (
        <ConversorDocumentos aoFechar={fechar} guardar={(r) => guardar(r, "upload")} />
      )}
    </>
  );
}

type Campo = RefObject<HTMLInputElement | null>;

// No celular, câmera e galeria; no computador, fotos e o scanner com as dicas (NM ONE).
function itensDoEscaner(): ItemDoPainel[] {
  if (estaNoCelular()) {
    return [
      {
        tracos: CAMERA,
        titulo: "Abrir a câmera",
        descricao: "Fotografe o papel agora",
        acao: "camera",
      },
      {
        tracos: GALERIA,
        titulo: "Escolher da galeria",
        descricao: "Fotos que já estão no celular",
        acao: "galeria",
      },
    ];
  }
  return [
    {
      tracos: GALERIA,
      titulo: "Escolher fotos do documento",
      descricao: "Uma foto por página, JPG ou PNG",
      acao: "galeria",
    },
    {
      tracos: ESCANEAR,
      titulo: "Abrir o scanner",
      descricao: "Com as dicas para uma boa foto",
      acao: "scanner",
    },
  ];
}

// Fora do painel: ele fecha ao abrir a câmera e os campos precisam continuar existindo.
function CamposDeFoto({
  cameraRef,
  galeriaRef,
  aoReceber,
}: {
  cameraRef: Campo;
  galeriaRef: Campo;
  aoReceber: (arquivos: File[]) => void;
}) {
  const receber = (campo: HTMLInputElement) => {
    const arquivos = Array.from(campo.files ?? []);
    campo.value = "";
    if (arquivos.length) aoReceber(arquivos);
  };
  return (
    <>
      <input
        ref={cameraRef}
        type="file"
        accept="image/*"
        capture="environment"
        className="hidden"
        aria-label="Câmera"
        onChange={(e) => receber(e.currentTarget)}
      />
      <input
        ref={galeriaRef}
        type="file"
        accept="image/*"
        multiple
        className="hidden"
        aria-label="Fotos do documento"
        onChange={(e) => receber(e.currentTarget)}
      />
    </>
  );
}

function PainelEscanear({ aoEscolher }: { aoEscolher: (escolha: Escolha) => void }) {
  return (
    <PainelDoTopo rotulo="Escanear documento" tracos={ESCANEAR} largura="w-80">
      {(fecharPainel) => (
        <>
          <Cabecalho
            tracos={ESCANEAR}
            titulo="Escanear documento"
            subtitulo="Vira PDF e vai para a pasta do cliente"
          />
          <div className="flex flex-col gap-0.5">
            {itensDoEscaner().map((item) => (
              <Opcao
                key={item.titulo}
                icone={<IconeDaOpcao tracos={item.tracos} />}
                titulo={item.titulo}
                descricao={item.descricao}
                aoEscolher={() => {
                  fecharPainel();
                  aoEscolher(item.acao);
                }}
              />
            ))}
          </div>
        </>
      )}
    </PainelDoTopo>
  );
}

// Do FERRAMENTAS do NM ONE só "Imagem para PDF" funciona aqui; as outras ficam fora do painel.
function PainelConverter({ aoEscolher }: { aoEscolher: () => void }) {
  return (
    <PainelDoTopo rotulo="Converter documento" tracos={CONVERTER} largura="w-[22rem]">
      {(fecharPainel) => (
        <>
          <Cabecalho
            tracos={CONVERTER}
            titulo="Converter documento"
            subtitulo={
              <>
                <Tracos tracos={ESCUDO} classe="size-3 text-marca-texto" /> No seu aparelho — nada
                vai para sites
              </>
            }
          />
          <Opcao
            icone={<MedalhaPdf />}
            titulo="Imagem para PDF"
            fim={<ParJpgPdf />}
            aoEscolher={() => {
              fecharPainel();
              aoEscolher();
            }}
          />
        </>
      )}
    </PainelDoTopo>
  );
}

// Medalha na cor do formato que sai (PDF) e o par "JPG → PDF" (NM ONE formatos.tsx).
function MedalhaPdf() {
  return (
    <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-destructive/10 text-destructive ring-1 ring-destructive/25 ring-inset">
      <Tracos tracos={GALERIA} classe="size-4" />
    </span>
  );
}

const SELO =
  "inline-flex h-5 items-center rounded-lg px-1.5 text-[10px] font-bold tracking-wide ring-1 ring-inset";

function ParJpgPdf() {
  return (
    <span className="inline-flex shrink-0 items-center gap-1 opacity-80 transition-opacity group-hover:opacity-100">
      <span className={`${SELO} bg-atencao/12 text-atencao ring-atencao/30`}>JPG</span>
      <Tracos tracos={SETA_DIREITA} classe="size-3 text-muted-foreground" />
      <span className={`${SELO} bg-destructive/12 text-destructive ring-destructive/30`}>PDF</span>
    </span>
  );
}
