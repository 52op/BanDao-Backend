#!/usr/bin/env python3
"""
多工具文档转换服务
部署在 Debian VM 上，Go 后端通过 HTTP 调用

转换路由：
  PDF → Word/DOCX  → pdf2docx
  PDF → Excel/XLSX → camelot
  Office → PDF     → LibreOffice
  其他             → LibreOffice

用法:
  python3 server.py                    # 默认端口 9090
  python3 server.py --port 9090        # 指定端口
  python3 server.py --secret mykey     # 设置访问密钥

依赖:
  sudo apt install libreoffice fonts-liberation ghostscript
  pip install pdf2docx camelot-py[cv] openpyxl
"""

import argparse
import os
import shutil
import subprocess
import sys
import tempfile
import time
from http.server import HTTPServer, BaseHTTPRequestHandler

# 允许的输出格式
ALLOWED_FORMATS = {
    "pdf", "doc", "docx", "xls", "xlsx", "ppt", "pptx",
    "html", "htm", "rtf", "txt", "csv",
    "odt", "ods", "odp",
}

# 格式 → 文件扩展名
FORMAT_EXT = {
    "doc": ".doc", "docx": ".docx", "pdf": ".pdf",
    "html": ".html", "htm": ".html", "rtf": ".rtf", "txt": ".txt",
    "odt": ".odt", "ods": ".ods", "odp": ".odp",
    "xlsx": ".xlsx", "pptx": ".pptx", "csv": ".csv",
    "xls": ".xls", "ppt": ".ppt",
}

# pdf2docx 原生输出格式（直接从 PDF 提取）
PDF2DOCX_FORMATS = {"doc", "docx"}

# camelot 输出格式（表格提取）
CAMELOT_FORMATS = {"xlsx"}

LIBREOFFICE = "/usr/bin/libreoffice"
SECRET = ""


def log(msg):
    sys.stderr.write(f"[{time.strftime('%Y-%m-%d %H:%M:%S')}] {msg}\n")


def run_libreoffice(cmd, timeout=120):
    """运行 LibreOffice 命令，返回 (returncode, stdout, stderr)"""
    result = subprocess.run(cmd, capture_output=True, timeout=timeout)
    stdout = result.stdout.decode("utf-8", errors="replace")
    stderr = result.stderr.decode("utf-8", errors="replace")
    return result.returncode, stdout, stderr


def find_output_file(output_dir, base_name, target_ext):
    """在输出目录中查找转换后的文件"""
    exact = os.path.join(output_dir, base_name + target_ext)
    if os.path.exists(exact):
        return exact
    for f in sorted(os.listdir(output_dir)):
        if f.startswith(base_name):
            return os.path.join(output_dir, f)
    candidates = sorted(os.listdir(output_dir))
    if candidates:
        return os.path.join(output_dir, candidates[0])
    return None


# ── 转换工具 ──────────────────────────────────────────────

def convert_pdf_to_word(input_path, target_format, output_path):
    """PDF → Word 使用 pdf2docx
    pdf2docx 只能输出 .docx，如需 .doc 再用 LibreOffice 转一次
    """
    try:
        from pdf2docx import Converter
        cv = Converter(input_path)
        cv.convert(output_path)
        cv.close()
    except ImportError:
        return 1, "", "pdf2docx not installed (pip install pdf2docx)"
    except Exception as e:
        return 1, "", f"pdf2docx error: {e}"

    # 如果目标是 .doc，用 LibreOffice 从 .docx 转
    if target_format == "doc":
        output_dir = os.path.dirname(output_path)
        docx_path = output_path  # 当前是 .docx
        rc, stdout, stderr = run_libreoffice([
            LIBREOFFICE, "--headless",
            "--convert-to", "doc",
            "--outdir", output_dir,
            docx_path,
        ])
        if rc == 0:
            found = find_output_file(output_dir, os.path.splitext(os.path.basename(docx_path))[0], ".doc")
            if found and found != docx_path:
                shutil.move(found, output_path.replace(".docx", ".doc"))
        # 删除中间 .docx
        if os.path.exists(docx_path):
            os.remove(docx_path)
        return rc, stdout, stderr

    return 0, "", ""


def convert_pdf_to_excel(input_path, output_path):
    """PDF → Excel 使用 camelot（表格提取）"""
    try:
        import camelot
        import openpyxl
    except ImportError:
        return 1, "", "camelot/openpyxl not installed (pip install 'camelot-py[cv]' openpyxl)"

    try:
        tables = camelot.read_pdf(input_path, pages="all")
    except Exception as e:
        return 1, "", f"camelot read error: {e}"

    if not tables:
        return 1, "", "no tables found in PDF"

    wb = openpyxl.Workbook()
    wb.remove(wb.active)  # 删除默认空 sheet

    for i, table in enumerate(tables):
        ws = wb.create_sheet(f"Table {i + 1}")
        df = table.df
        for r_idx, row in enumerate(df.values.tolist(), 1):
            for c_idx, cell in enumerate(row, 1):
                ws.cell(row=r_idx, column=c_idx, value=str(cell) if cell else "")

    if not wb.sheetnames:
        wb.create_sheet("Sheet1")

    wb.save(output_path)
    return 0, "", ""


def convert_with_libreoffice(input_path, target_format, output_dir):
    """LibreOffice headless 转换"""
    cmd = [
        LIBREOFFICE, "--headless",
        "--convert-to", target_format,
        "--outdir", output_dir,
        input_path,
    ]
    return run_libreoffice(cmd)


# ── 路由逻辑 ──────────────────────────────────────────────

def route_conversion(input_path, input_name, target_format, output_path, tmpdir):
    """根据输入格式和目标格式选择转换工具"""
    input_ext = os.path.splitext(input_name)[1].lower()

    if input_ext == ".pdf":
        # ── PDF 输入 ──
        if target_format in PDF2DOCX_FORMATS:
            log(f"route: pdf2docx (PDF → {target_format})")
            return convert_pdf_to_word(input_path, target_format, output_path)

        if target_format in CAMELOT_FORMATS:
            log(f"route: camelot (PDF → {target_format})")
            return convert_pdf_to_excel(input_path, output_path)

        # PDF → HTML/TXT/PDF 等，LibreOffice (Draw) 可以处理
        log(f"route: libreoffice (PDF → {target_format})")
        output_dir = os.path.join(tmpdir, "lo_out")
        os.makedirs(output_dir)
        rc, stdout, stderr = convert_with_libreoffice(input_path, target_format, output_dir)
        if rc == 0:
            base_name = os.path.splitext(input_name)[0]
            output_ext = FORMAT_EXT.get(target_format, f".{target_format}")
            found = find_output_file(output_dir, base_name, output_ext)
            if found:
                shutil.copy2(found, output_path)
            else:
                rc = 1
                stderr = "libreoffice: no output file"
        return rc, stdout, stderr

    else:
        # ── 非 PDF 输入：Office → PDF 或 Office → Office ──
        log(f"route: libreoffice ({input_ext} → {target_format})")
        output_dir = os.path.join(tmpdir, "lo_out")
        os.makedirs(output_dir)
        rc, stdout, stderr = convert_with_libreoffice(input_path, target_format, output_dir)
        if rc == 0:
            base_name = os.path.splitext(input_name)[0]
            output_ext = FORMAT_EXT.get(target_format, f".{target_format}")
            found = find_output_file(output_dir, base_name, output_ext)
            if found:
                shutil.copy2(found, output_path)
            else:
                rc = 1
                stderr = "libreoffice: no output file"
        return rc, stdout, stderr


# ── HTTP Handler ───────────────────────────────────────────

class ConvertHandler(BaseHTTPRequestHandler):
    def log_message(self, format, *args):
        log(format % args)

    def do_POST(self):
        if self.path != "/convert":
            self.send_error(404)
            return

        # 验证密钥
        if SECRET:
            auth = self.headers.get("X-Convert-Secret", "")
            if auth != SECRET:
                self.send_error(403, "forbidden")
                return

        # 解析 multipart form data
        content_type = self.headers.get("Content-Type", "")
        if "multipart/form-data" not in content_type:
            self.send_error(400, "expected multipart/form-data")
            return

        try:
            import cgi
            environ = {
                "REQUEST_METHOD": "POST",
                "CONTENT_TYPE": content_type,
                "CONTENT_LENGTH": self.headers.get("Content-Length", "0"),
            }
            form = cgi.FieldStorage(
                fp=self.rfile,
                headers=self.headers,
                environ=environ,
            )
        except Exception as e:
            self.send_error(400, f"parse error: {e}")
            return

        target_format = form.getfirst("target_format", "")
        if target_format not in ALLOWED_FORMATS:
            self.send_error(400, f"unsupported format: {target_format}")
            return

        file_field = form["file"]
        if not file_field.filename:
            self.send_error(400, "no file uploaded")
            return

        input_data = file_field.file.read()
        if not input_data:
            self.send_error(400, "empty file")
            return

        tmpdir = tempfile.mkdtemp(prefix="convert_")
        try:
            input_name = file_field.filename
            input_path = os.path.join(tmpdir, input_name)
            with open(input_path, "wb") as f:
                f.write(input_data)

            base_name = os.path.splitext(input_name)[0]
            output_ext = FORMAT_EXT.get(target_format, f".{target_format}")
            output_path = os.path.join(tmpdir, base_name + output_ext)

            log(f"input={input_name} ({len(input_data)} bytes) → {target_format}")

            rc, stdout, stderr = route_conversion(
                input_path, input_name, target_format, output_path, tmpdir
            )

            log(f"rc={rc} stderr={stderr[:300]}")

            if rc != 0:
                self.send_error(500, f"conversion failed: {stderr[:500]}")
                return

            if not os.path.exists(output_path) or os.path.getsize(output_path) == 0:
                self.send_error(500, "no output file or empty output")
                return

            with open(output_path, "rb") as f:
                output_data = f.read()

            out_name = base_name + output_ext
            self.send_response(200)
            self.send_header("Content-Type", "application/octet-stream")
            self.send_header("Content-Disposition", f'attachment; filename="{out_name}"')
            self.send_header("Content-Length", str(len(output_data)))
            self.end_headers()
            self.wfile.write(output_data)

        except subprocess.TimeoutExpired:
            self.send_error(504, "conversion timeout")
        except Exception as e:
            self.send_error(500, str(e))
        finally:
            shutil.rmtree(tmpdir, ignore_errors=True)

    def do_GET(self):
        if self.path == "/health":
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(b'{"status":"ok"}')
        else:
            self.send_error(404)


# ── 启动 ──────────────────────────────────────────────────

def main():
    parser = argparse.ArgumentParser(description="文档转换服务")
    parser.add_argument("--port", type=int, default=9090, help="监听端口 (default: 9090)")
    parser.add_argument("--secret", default="", help="访问密钥 (空=不限制)")
    parser.add_argument("--host", default="0.0.0.0", help="监听地址")
    args = parser.parse_args()

    global SECRET
    SECRET = args.secret

    # 检查依赖
    missing = []
    if not os.path.exists(LIBREOFFICE):
        missing.append("libreoffice (apt install libreoffice)")
    try:
        import pdf2docx
    except ImportError:
        missing.append("pdf2docx (pip install pdf2docx)")
    try:
        import camelot
    except ImportError:
        missing.append("camelot (pip install 'camelot-py[cv]')")
    try:
        import openpyxl
    except ImportError:
        missing.append("openpyxl (pip install openpyxl)")

    if missing:
        print("缺少依赖:")
        for m in missing:
            print(f"  - {m}")
        print("\n安装命令:")
        print("  sudo apt install libreoffice fonts-liberation")
        print("  pip install pdf2docx 'camelot-py[cv]' openpyxl")
        sys.exit(1)

    server = HTTPServer((args.host, args.port), ConvertHandler)
    print(f"文档转换服务启动: {args.host}:{args.port}")
    print(f"  LibreOffice: {LIBREOFFICE}")
    print(f"  pdf2docx: PDF→Word")
    print(f"  camelot: PDF→Excel")
    if SECRET:
        print("  访问密钥: 已启用")
    else:
        print("  警告: 未设置访问密钥，建议用 --secret 启用")
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        print("\n服务已停止")
        server.server_close()


if __name__ == "__main__":
    main()
