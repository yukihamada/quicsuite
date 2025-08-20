#!/usr/bin/env ruby

require 'xcodeproj'
require 'pathname'

# プロジェクトを開く
project_path = 'QuicPair.xcodeproj'
project = Xcodeproj::Project.open(project_path)

# メインターゲットを取得
main_target = project.targets.find { |t| t.name == 'QuicPair' }

# ファイルを追加する関数
def add_file_to_group(project, group, file_path, main_target)
  return unless File.exist?(file_path)
  
  # すでに存在するか確認
  file_name = File.basename(file_path)
  existing_file = group.files.find { |f| f.display_name == file_name }
  
  if existing_file
    puts "File already exists: #{file_name}"
    return
  end
  
  # ファイル参照を追加
  file_ref = group.new_reference(file_path)
  
  # ビルドフェーズに追加
  main_target.source_build_phase.add_file_reference(file_ref)
  
  puts "Added: #{file_name}"
end

# QuicPairグループを取得
quicpair_group = project.main_group.children.find { |g| g.display_name == 'QuicPair' }

# Servicesグループを取得または作成
services_group = quicpair_group.children.find { |g| g.display_name == 'Services' }
if services_group.nil?
  services_group = quicpair_group.new_group('Services')
end

# Viewsグループを取得または作成
views_group = quicpair_group.children.find { |g| g.display_name == 'Views' }
if views_group.nil?
  views_group = quicpair_group.new_group('Views')
end

# Servicesファイルを追加
services_files = [
  'QuicPair/Services/ModelManager.swift',
  'QuicPair/Services/LicenseManager.swift',
  'QuicPair/Services/OllamaInstaller.swift',
  'QuicPair/Services/UpdateManager.swift'
]

services_files.each do |file|
  add_file_to_group(project, services_group, file, main_target)
end

# Viewsファイルを追加
views_files = [
  'QuicPair/Views/LaunchView.swift',
  'QuicPair/Views/ModelSelectionView.swift',
  'QuicPair/Views/ProUpgradeView.swift',
  'QuicPair/Views/StartupView.swift'
]

views_files.each do |file|
  add_file_to_group(project, views_group, file, main_target)
end

# プロジェクトを保存
project.save

puts "Project updated successfully!"