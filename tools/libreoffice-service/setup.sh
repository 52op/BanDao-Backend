#!/bin/bash
# Debian 12 上安装 LibreOffice + 转换服务
# 用法: sudo bash setup.sh [密钥]

set -e

SECRET="${1:-}"

echo "=== 1. 安装 LibreOffice + 系统依赖 ==="
apt update
apt install -y libreoffice fonts-liberation ghostscript python3-pip

echo "=== 1.5. 安装 Python 依赖 ==="
pip3 install pdf2docx "camelot-py[cv]" openpyxl --break-system-packages

echo "=== 2. 创建服务目录 ==="
mkdir -p /opt/libreoffice-service
cp server.py /opt/libreoffice-service/
chmod +x /opt/libreoffice-service/server.py

echo "=== 3. 创建系统用户 ==="
id -u libreoffice &>/dev/null || useradd -r -s /bin/false libreoffice

echo "=== 4. 配置 systemd 服务 ==="
# 根据是否设置密钥生成不同的 ExecStart
if [ -n "$SECRET" ]; then
    EXEC_CMD="/usr/bin/python3 /opt/libreoffice-service/server.py --port 9090 --secret ${SECRET}"
else
    EXEC_CMD="/usr/bin/python3 /opt/libreoffice-service/server.py --port 9090"
fi

cat > /etc/systemd/system/libreoffice-service.service << EOF
[Unit]
Description=Document Conversion Service (LibreOffice + pdf2docx + camelot)
After=network.target

[Service]
Type=simple
User=libreoffice
WorkingDirectory=/opt/libreoffice-service
ExecStart=${EXEC_CMD}
Environment=HOME=/tmp
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable libreoffice-service
systemctl start libreoffice-service

echo ""
echo "=== 完成 ==="
echo "服务状态: systemctl status libreoffice-service"
echo "查看日志: journalctl -u libreoffice-service -f"
echo "健康检查: curl http://localhost:9090/health"
echo ""
if [ -n "$SECRET" ]; then
    echo "访问密钥: $SECRET"
    echo "Go 后端 config.toml 配置:"
    echo "  libreoffice_api_url = \"http://$(hostname -I | awk '{print $1}'):9090\""
    echo "  libreoffice_secret = \"${SECRET}\""
else
    echo "警告: 未设置密钥！"
    echo "Go 后端 config.toml 配置:"
    echo "  libreoffice_api_url = \"http://$(hostname -I | awk '{print $1}'):9090\""
fi
