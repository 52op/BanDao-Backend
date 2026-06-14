#!/usr/bin/env python3
"""
LibreOffice HTTP 转换服务
部署在 Debian VM 上，Go 后端通过 HTTP 调用

用法:
  python3 server.py                    # 默认端口 9090
  python3 server.py --port 9090        # 指定端口
  python3 server.py --secret mykey     # 设置访问密钥

systemd 服务文件见同目录 libreoffice-service.service
"""

import argparse
import os
import shutil
import subprocess
import sys
import tempfile
import time
from http.server import HTTPServer, BaseHTTPRequestHandler
from urllib.parse import parse_qs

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

LIBREOFFICE = "/usr/bin/libreoffice"
SECRET = ""


class ConvertHandler(BaseHTTPRequestHandler):
    def log_message(self, format, *args):
        sys.stderr.write(f"[{time.strftime('%Y-%m-%d %H:%M:%S')}] {format % args}\n")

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

        # 用 cgi 模块解析（Python stdlib）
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

        # 提取 target_format
        target_format = form.getfirst("target_format", "")
        if target_format not in ALLOWED_FORMATS:
            self.send_error(400, f"unsupported format: {target_format}")
            return

        # 提取文件
        file_field = form["file"]
        if not file_field.filename:
            self.send_error(400, "no file uploaded")
            return

        input_data = file_field.file.read()
        if not input_data:
            self.send_error(400, "empty file")
            return

        # 创建临时目录
        tmpdir = tempfile.mkdtemp(prefix="loconvert_")
        try:
            # 写入输入文件（保留原扩展名）
            input_name = file_field.filename
            input_path = os.path.join(tmpdir, input_name)
            with open(input_path, "wb") as f:
                f.write(input_data)

            # 调用 LibreOffice
            output_dir = os.path.join(tmpdir, "output")
            os.makedirs(output_dir)

            cmd = [
                LIBREOFFICE,
                "--headless",
                "--convert-to", target_format,
                "--outdir", output_dir,
                input_path,
            ]

            result = subprocess.run(
                cmd,
                capture_output=True,
                timeout=120,
                cwd=tmpdir,
            )

            if result.returncode != 0:
                stderr = result.stderr.decode("utf-8", errors="replace")
                self.send_error(500, f"libreoffice failed: {stderr[:500]}")
                return

            # 找到输出文件
            base_name = os.path.splitext(input_name)[0]
            output_ext = FORMAT_EXT.get(target_format, f".{target_format}")
            output_path = os.path.join(output_dir, base_name + output_ext)

            if not os.path.exists(output_path):
                # LibreOffice 有时用小写扩展名
                candidates = os.listdir(output_dir)
                if candidates:
                    output_path = os.path.join(output_dir, candidates[0])
                else:
                    self.send_error(500, "no output file")
                    return

            # 读取输出并返回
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


def main():
    parser = argparse.ArgumentParser(description="LibreOffice HTTP 转换服务")
    parser.add_argument("--port", type=int, default=9090, help="监听端口 (default: 9090)")
    parser.add_argument("--secret", default="", help="访问密钥 (空=不限制)")
    parser.add_argument("--host", default="0.0.0.0", help="监听地址")
    args = parser.parse_args()

    global SECRET
    SECRET = args.secret

    # 检查 LibreOffice
    if not os.path.exists(LIBREOFFICE):
        print(f"错误: LibreOffice 未安装或路径不对 ({LIBREOFFICE})")
        print("安装: sudo apt install libreoffice")
        sys.exit(1)

    server = HTTPServer((args.host, args.port), ConvertHandler)
    print(f"LibreOffice 转换服务启动: {args.host}:{args.port}")
    if SECRET:
        print(f"访问密钥: 已启用")
    else:
        print(f"警告: 未设置访问密钥，建议用 --secret 启用")
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        print("\n服务已停止")
        server.server_close()


if __name__ == "__main__":
    main()
