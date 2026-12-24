
/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gis_grid` (
  `id` int NOT NULL AUTO_INCREMENT,
  `kind` varchar(16) NOT NULL COMMENT '片区网格 / 责任网格 / 自治网格',
  `level` tinyint NOT NULL COMMENT '1 片区 2 责任 3 自治',
  `code` varchar(64) NOT NULL,
  `name` varchar(255) NOT NULL,
  `parent_code` varchar(64) DEFAULT NULL COMMENT '上级网格 code，片区为空',
  `jiedao` varchar(64) NOT NULL,
  `ztype` varchar(32) DEFAULT NULL COMMENT '网格细分类型：居委网格/拓展网格/街面网格',
  `area_meters` double DEFAULT NULL,
  `center_lng` double DEFAULT NULL,
  `center_lat` double DEFAULT NULL,
  `geometry` longtext NOT NULL COMMENT 'WGS-84 MULTIPOLYGON',
  `attrs` json DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_kind_jd_code` (`kind`,`jiedao`,`code`),
  KEY `idx_parent` (`parent_code`),
  KEY `idx_jd` (`jiedao`),
  KEY `idx_level` (`level`)
) ENGINE=InnoDB AUTO_INCREMENT=6733 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gis_community` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL,
  `region_xq` varchar(255) DEFAULT NULL COMMENT 'poi 里对应的 region_xq，可能与 name 不同',
  `jiedao` varchar(64) DEFAULT NULL COMMENT '街镇，取自 poi 的 region_jd，已归一',
  `type_name` varchar(32) NOT NULL DEFAULT 'community',
  `source` varchar(16) DEFAULT NULL COMMENT 'xq=region_xq 聚合 / grid=居委网格 / both',
  `addresses` json DEFAULT NULL COMMENT '多个地址，按出现次数降序，最多 10 个',
  `center_lng` double DEFAULT NULL,
  `center_lat` double DEFAULT NULL,
  `geometry` longtext COMMENT 'WGS-84 MULTIPOLYGON WKT，无面为 NULL',
  `grid_name` varchar(64) DEFAULT NULL,
  `grid_code` varchar(32) DEFAULT NULL,
  `alias` json DEFAULT NULL,
  `region_jw` varchar(64) DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_name` (`name`),
  KEY `idx_grid` (`grid_code`),
  KEY `idx_jw` (`region_jw`),
  KEY `idx_jiedao` (`jiedao`),
  KEY `idx_xq` (`region_xq`)
) ENGINE=InnoDB AUTO_INCREMENT=2079 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gis_building` (
  `id` int NOT NULL AUTO_INCREMENT,
  `uid` varchar(64) NOT NULL COMMENT '来源 poi.uid（合并后取第一条）',
  `building_no` varchar(32) DEFAULT NULL COMMENT '楼栋编号，如 10号 / A栋',
  `type_name` varchar(32) NOT NULL DEFAULT 'building',
  `center_lng` double DEFAULT NULL,
  `center_lat` double DEFAULT NULL,
  `geometry` longtext COMMENT 'WGS-84 MULTIPOLYGON WKT，无面为 NULL',
  `grid_name` varchar(64) DEFAULT NULL,
  `grid_code` varchar(32) DEFAULT NULL,
  `community_id` int DEFAULT NULL,
  `village_id` int DEFAULT NULL,
  `village_name` varchar(255) DEFAULT NULL,
  `community_name` varchar(255) DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_uid` (`uid`),
  KEY `idx_comm` (`community_id`),
  KEY `idx_grid` (`grid_code`),
  KEY `idx_village` (`village_id`)
) ENGINE=InnoDB AUTO_INCREMENT=112311 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gis_poi` (
  `id` int NOT NULL AUTO_INCREMENT,
  `uid` varchar(64) NOT NULL,
  `name` varchar(255) DEFAULT NULL,
  `type_name` varchar(255) DEFAULT NULL,
  `exttype` varchar(32) DEFAULT NULL,
  `addresses` json DEFAULT NULL,
  `alias` json DEFAULT NULL,
  `jiedao` varchar(64) DEFAULT NULL,
  `region_jw` varchar(64) DEFAULT NULL,
  `grid_code` varchar(32) DEFAULT NULL,
  `grid_name` varchar(64) DEFAULT NULL,
  `lng` double DEFAULT NULL,
  `lat` double DEFAULT NULL,
  `point_x` double DEFAULT NULL,
  `point_y` double DEFAULT NULL,
  `community_id` int DEFAULT NULL,
  `community_name` varchar(255) DEFAULT NULL,
  `village_id` int DEFAULT NULL,
  `village_name` varchar(255) DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_uid` (`uid`),
  KEY `idx_comm` (`community_id`),
  KEY `idx_village` (`village_id`),
  KEY `idx_exttype` (`exttype`),
  KEY `idx_name` (`name`(64)),
  KEY `idx_type` (`type_name`(64)),
  FULLTEXT KEY `ft_name` (`name`) /*!50100 WITH PARSER `ngram` */ 
) ENGINE=InnoDB AUTO_INCREMENT=219241 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gis_village` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL,
  `jiedao` varchar(64) DEFAULT NULL COMMENT '街镇，取自 poi 的 region_jd，已归一',
  `type_name` varchar(32) NOT NULL DEFAULT 'village',
  `source` varchar(16) DEFAULT NULL COMMENT 'poi=poi 聚合 / grid=自治网格 / both',
  `addresses` json DEFAULT NULL COMMENT '多个地址，按出现次数降序，最多 10 个',
  `center_lng` double DEFAULT NULL,
  `center_lat` double DEFAULT NULL,
  `geometry` longtext COMMENT 'WGS-84 MULTIPOLYGON WKT，取自 grid 表的自治网格；接口不给村界',
  `grid_name` varchar(64) DEFAULT NULL,
  `grid_code` varchar(32) DEFAULT NULL,
  `alias` json DEFAULT NULL,
  `region_jw` varchar(64) DEFAULT NULL COMMENT '村民委员会全名',
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_name_jd` (`name`,`jiedao`),
  KEY `idx_grid` (`grid_code`),
  KEY `idx_jw` (`region_jw`),
  KEY `idx_jiedao` (`jiedao`)
) ENGINE=InnoDB AUTO_INCREMENT=109 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

