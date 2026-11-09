// @vitest-environment happy-dom
import type { Attachment, UploadContext } from "@crewstead/api-client";
import { act, renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useAttachmentTransfer } from "./useAttachmentTransfer";
import type { Client } from "../e2ee/runtime";

const mocks = vi.hoisted(() => ({
  upload: vi.fn(),
  downloadUrl: vi.fn(),
  remove: vi.fn(),
  encryptedUpload: vi.fn(),
  encryptedDownload: vi.fn(),
  toast: vi.fn(),
  toastError: vi.fn(),
}));
vi.mock("@crewstead/api-client", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@crewstead/api-client")>()),
  uploadFile: mocks.upload,
  getDownloadUrl: mocks.downloadUrl,
  deleteAttachment: mocks.remove,
}));
vi.mock("../e2ee/encryptedFiles", () => ({
  uploadEncryptedFile: mocks.encryptedUpload,
  downloadEncryptedFile: mocks.encryptedDownload,
  describeDownloadFailure: () => "locked",
}));
vi.mock("../design/toast", () => ({
  toast: mocks.toast,
  toastError: mocks.toastError,
}));

const client = {} as Client;
const context: UploadContext = {
  contextType: "conversation",
  contextId: "chat",
};
const item = {
  id: "file",
  name: "picture.png",
  contentType: "image/png",
  size: 2,
} as Attachment;
const names = new Map([["file", "picture.png"]]);
const reload = vi.fn();
const cryptoFor = vi.fn(async () => null);
function setup() {
  return renderHook(() =>
    useAttachmentTransfer({
      client,
      context,
      names,
      reload,
      cryptoFor,
      domainKind: () => "chat",
    }),
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  cryptoFor.mockResolvedValue(null);
});

describe("attachment transfer", () => {
  it("rejects empty and oversized uploads before contacting the server", async () => {
    const { result } = setup();
    const file = new File([], "empty.txt");
    await act(() => result.current.upload(file));
    expect(mocks.upload).not.toHaveBeenCalled();
    expect(mocks.toastError).toHaveBeenCalledWith(
      expect.stringContaining("500 MB"),
      expect.anything(),
    );
  });

  it("uploads plaintext and reloads, or reports an upload failure", async () => {
    const { result } = setup();
    const file = new File(["data"], "file.txt");
    await act(() => result.current.upload(file));
    expect(mocks.upload).toHaveBeenCalledWith(
      client,
      context,
      file,
      expect.any(Function),
      undefined,
      undefined,
    );
    expect(reload).toHaveBeenCalledOnce();
    expect(result.current.progress).toBeNull();
    mocks.upload.mockRejectedValueOnce(new Error("offline"));
    await act(() => result.current.upload(file));
    expect(mocks.toastError).toHaveBeenCalledWith(
      expect.stringContaining("Não foi possível enviar"),
      expect.anything(),
    );
  });

  it("only previews small supported images", async () => {
    const { result } = setup();
    mocks.downloadUrl.mockResolvedValue("https://files.example.test/image");
    expect(await result.current.preview(item)).toBe(
      "https://files.example.test/image",
    );
    expect(
      await result.current.preview({ ...item, contentType: "text/plain" }),
    ).toBeNull();
    expect(
      await result.current.preview({ ...item, size: 13 << 20 }),
    ).toBeNull();
    expect(mocks.downloadUrl).toHaveBeenCalledOnce();
  });

  it("refuses a malformed or locked encrypted preview", async () => {
    const { result } = setup();
    mocks.downloadUrl.mockResolvedValue("https://files.example.test/image");
    await expect(
      result.current.preview({ ...item, bodyEncrypted: true }),
    ).rejects.toThrow("malformed");
    await expect(
      result.current.preview({
        ...item,
        bodyEncrypted: true,
        uploaderId: "user",
        bodySignerDeviceId: "device",
      }),
    ).rejects.toThrow("locked");
  });

  it("reports locked encrypted downloads and deletion failures", async () => {
    const { result } = setup();
    await act(() => result.current.download({ ...item, bodyEncrypted: true }));
    expect(mocks.encryptedDownload).not.toHaveBeenCalled();
    expect(mocks.toastError).toHaveBeenCalledWith(
      expect.stringContaining("Desbloqueie"),
      expect.anything(),
    );
    mocks.remove.mockRejectedValueOnce(new Error("forbidden"));
    await act(() => result.current.remove(item));
    expect(mocks.toastError).toHaveBeenCalledWith(
      "Você não pode remover este arquivo.",
      expect.anything(),
    );
  });

  it("reloads after deleting an attachment", async () => {
    const { result } = setup();
    await act(() => result.current.remove(item));
    expect(mocks.remove).toHaveBeenCalledWith(client, "file");
    expect(reload).toHaveBeenCalledOnce();
  });
});
