import type { UseMutationResult } from "@tanstack/react-query";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { detalheDoErro } from "../../api/problema";
import { useBaixarDocx, useBaixarPdf } from "../api/minuta";

function nomeDoArquivo(titulo: string, extensao: string): string {
  return `${titulo.replace(/[\\/:*?"<>|]/g, "").trim() || "minuta"}.${extensao}`;
}

function salvarArquivo(arquivo: Blob, nome: string) {
  const url = URL.createObjectURL(arquivo);
  const link = document.createElement("a");
  link.href = url;
  link.download = nome;
  link.click();
  // o navegador precisa do endereço até começar a baixar
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

// o motivo do servidor vem sem acento; a tela diz o mesmo com as palavras do escritório
function erroDoPdf(erro: Error): string {
  if (ehStatus(erro, 409)) {
    return "A minuta não está pronta para virar PDF ou o modelo .docx dela não abre.";
  }
  if (ehStatus(erro, 429)) return "Muitos PDFs seguidos. Espere um minuto.";
  if (ehStatus(erro, 503) && detalheDoErro(erro)?.includes("andamento") === true) {
    return "Outro PDF do escritório está sendo gerado agora. Tente de novo em instantes.";
  }
  return "Não deu para gerar o PDF agora. Tente de novo; o .docx continua disponível ao lado.";
}

function BotaoDeBaixar(p: {
  baixar: UseMutationResult<Blob, Error, void>;
  nome: string;
  rotulo: string;
  gerando: string;
  travado: boolean;
}) {
  return (
    <Button
      variante="contorno"
      className="h-8"
      disabled={p.travado || p.baixar.isPending}
      onClick={() =>
        p.baixar.mutate(undefined, {
          onSuccess: (arquivo) => salvarArquivo(arquivo, p.nome),
        })
      }
    >
      {p.baixar.isPending ? p.gerando : p.rotulo}
    </Button>
  );
}

// o arquivo sai da versão gravada: com texto não salvo, salvar vem antes
export function Exportar({
  minutaId,
  titulo,
  travado,
}: {
  minutaId: string;
  titulo: string;
  travado: boolean;
}) {
  const docx = useBaixarDocx(minutaId);
  const pdf = useBaixarPdf(minutaId);
  return (
    <div className="flex flex-col items-end gap-1">
      <div className="flex gap-2">
        <BotaoDeBaixar
          baixar={docx}
          nome={nomeDoArquivo(titulo, "docx")}
          rotulo="Baixar .docx"
          gerando="Gerando .docx"
          travado={travado}
        />
        <BotaoDeBaixar
          baixar={pdf}
          nome={nomeDoArquivo(titulo, "pdf")}
          rotulo="Baixar PDF"
          gerando="Gerando PDF"
          travado={travado}
        />
      </div>
      {docx.isError && (
        <p role="alert" className="text-xs text-destructive">
          Não deu para gerar o .docx. Tente de novo em instantes.
        </p>
      )}
      {pdf.isError && (
        <div className="flex max-w-[360px] flex-col items-end gap-1">
          <p role="alert" className="text-right text-xs text-destructive">
            {erroDoPdf(pdf.error)}
          </p>
          {/* reserva enquanto o servidor não converte (sem LibreOffice): a impressão do navegador da 011 */}
          <Button variante="fantasma" className="h-7 text-xs" onClick={() => window.print()}>
            Imprimir como PDF pelo navegador
          </Button>
        </div>
      )}
    </div>
  );
}
