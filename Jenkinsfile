// Pipeline de infraestrutura no Jenkins (agente "ops" na VM de operação, dentro da VNet).
// Valida tudo o que é infraestrutura, aplica o Ansible na VM de operação com aprovação manual e roda,
// toda noite, o e2e completo no kind. A aplicação é entregue pelo GitLab CI + ArgoCD.
//
// Credenciais no Jenkins:
//   ops-ssh-key        chave SSH do usuário carteiro na VM de operação
//   ansible-vault-pass arquivo com a senha do Ansible Vault
pipeline {
  agent { label 'ops' }

  options {
    timestamps()
    timeout(time: 60, unit: 'MINUTES')
    disableConcurrentBuilds()
    buildDiscarder(logRotator(numToKeepStr: '30'))
  }

  triggers {
    cron(env.BRANCH_NAME == 'main' ? 'H 3 * * *' : '')
  }

  parameters {
    booleanParam(name: 'APLICAR_ANSIBLE', defaultValue: false, description: 'Aplicar site.yml na VM de operação depois das validações')
  }

  environment {
    TF_IN_AUTOMATION = 'true'
  }

  stages {
    stage('Validações') {
      parallel {
        stage('shell') { steps { sh 'make lint-shell' } }
        stage('kubernetes') { steps { sh 'make lint-k8s' } }
        stage('ansible') { steps { sh 'make lint-ansible' } }
        stage('puppet') { steps { sh 'make lint-puppet' } }
        stage('gerados') { steps { sh 'make dashboard-check' } }
        stage('terraform') { steps { sh 'make lint-terraform test-terraform' } }
      }
    }

    stage('Ansible: check (dry-run)') {
      when { allOf { branch 'main'; expression { params.APLICAR_ANSIBLE } } }
      steps {
        withCredentials([
          sshUserPrivateKey(credentialsId: 'ops-ssh-key', keyFileVariable: 'SSH_KEY', usernameVariable: 'SSH_USER'),
          file(credentialsId: 'ansible-vault-pass', variable: 'VAULT_PASS')
        ]) {
          dir('infra/ansible') {
            sh '''
              ansible-galaxy collection install -r requirements.yml -p collections
              ansible-playbook -i inventories/azure/hosts.yml site.yml \
                --private-key "$SSH_KEY" -u "$SSH_USER" --vault-password-file "$VAULT_PASS" \
                --check --diff | tee ansible-check.log
            '''
          }
        }
        archiveArtifacts artifacts: 'infra/ansible/ansible-check.log'
      }
    }

    stage('Ansible: aplicar') {
      when { allOf { branch 'main'; expression { params.APLICAR_ANSIBLE } } }
      steps {
        input message: 'Revisou o diff do check? Aplicar na VM de operação?', ok: 'Aplicar'
        withCredentials([
          sshUserPrivateKey(credentialsId: 'ops-ssh-key', keyFileVariable: 'SSH_KEY', usernameVariable: 'SSH_USER'),
          file(credentialsId: 'ansible-vault-pass', variable: 'VAULT_PASS')
        ]) {
          dir('infra/ansible') {
            sh '''
              ansible-playbook -i inventories/azure/hosts.yml site.yml \
                --private-key "$SSH_KEY" -u "$SSH_USER" --vault-password-file "$VAULT_PASS"
            '''
          }
        }
      }
    }

    stage('e2e noturno (kind)') {
      when { allOf { branch 'main'; triggeredBy 'TimerTrigger' } }
      steps {
        sh 'CLUSTER=carteiro-jenkins-$BUILD_NUMBER ./scripts/k8s-smoke.sh'
      }
    }
  }

  post {
    failure {
      mail to: 'ops@carteiro.local',
           subject: "Jenkins: ${env.JOB_NAME} #${env.BUILD_NUMBER} falhou",
           body: "Detalhes: ${env.BUILD_URL}"
    }
  }
}
