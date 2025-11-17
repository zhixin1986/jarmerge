#!/bin/bash

echo "=== JAR包合并工具演示 ==="

# 创建演示目录
mkdir -p demo
cd demo

# 创建测试文件
echo "创建测试文件..."
mkdir -p app lib1 lib2

# 创建应用文件
echo "Main-Class: com.example.App" > app/MANIFEST.MF
echo "package com.example; public class App { public static void main(String[] args) { System.out.println(\"Hello World\"); } }" > app/App.java

# 创建库文件
echo "package com.example.lib; public class Utils { public static void print() { System.out.println(\"Utils\"); } }" > lib1/Utils.java
echo "version=1.0" > lib1/version.properties

echo "package com.example.lib2; public class Helper { public static void help() { System.out.println(\"Helper\"); } }" > lib2/Helper.java
echo "config=test" > lib2/config.properties

# 创建JAR文件（使用zip命令模拟）
echo "创建JAR文件..."
cd app && zip -r ../app.jar . && cd ..
cd lib1 && zip -r ../lib1.jar . && cd ..
cd lib2 && zip -r ../lib2.jar . && cd ..

# 显示原始JAR内容
echo -e "\n=== 原始JAR文件内容 ==="
echo "app.jar:"
unzip -l app.jar

echo -e "\nlib1.jar:"
unzip -l lib1.jar

echo -e "\nlib2.jar:"
unzip -l lib2.jar

# 使用工具合并JAR文件
echo -e "\n=== 合并JAR文件 ==="
../jarmerge merge app.jar lib1.jar lib2.jar -o merged.jar -v

# 显示合并后的内容
echo -e "\n=== 合并后的JAR文件内容 ==="
unzip -l merged.jar

# 演示排除模式
echo -e "\n=== 演示排除模式 ==="
../jarmerge merge app.jar lib1.jar lib2.jar -o merged-no-props.jar --exclude "*.properties" -v

echo -e "\n合并后的JAR文件（排除.properties）:"
unzip -l merged-no-props.jar

# 演示覆盖模式
echo -e "\n=== 演示覆盖模式 ==="
../jarmerge merge app.jar lib1.jar lib2.jar -o merged-overwrite.jar --overwrite -v

echo -e "\n=== 演示完成 ==="

# 清理
cd ..
rm -rf demo
