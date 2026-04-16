#!/bin/bash

set -e

echo "Installing NGINX Ingress Controller..."

if ! command -v helm &> /dev/null; then
    echo "Helm not found. Installing Helm..."
    curl https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash
fi

helm repo add ingress-nginx https://kubernetes.github.io/ingress-nginx
helm repo update

helm upgrade --install ingress-nginx ingress-nginx/ingress-nginx \
  --namespace ingress-nginx \
  --create-namespace \
  --set controller.service.type=LoadBalancer \
  --set controller.service.externalTrafficPolicy=Local

echo "Waiting for ingress controller to be ready..."
kubectl wait --namespace ingress-nginx \
  --for=condition=ready pod \
  --selector=app.kubernetes.io/component=controller \
  --timeout=300s

echo ""
echo "Ingress controller installed!"
echo ""
echo "Getting ingress controller IP..."
sleep 10
INGRESS_IP=$(kubectl get svc -n ingress-nginx ingress-nginx-controller -o jsonpath='{.status.loadBalancer.ingress[0].ip}' 2>/dev/null || echo "")
if [ -n "$INGRESS_IP" ]; then
    echo "Ingress Controller IP: $INGRESS_IP"
    echo ""
    echo "Frontend will be available at: http://$INGRESS_IP"
    echo "Backend API will be available at: http://$INGRESS_IP/api/players"
else
    echo "Ingress IP not assigned yet. Check with:"
    echo "  kubectl get svc -n ingress-nginx ingress-nginx-controller"
fi

